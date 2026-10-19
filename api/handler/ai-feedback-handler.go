package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/chat"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// aiFeedbackListLimit mirrors the cap ListPatientAiHistoryHandler already uses,
// so the two screens agree on how far back they look.
const aiFeedbackListLimit = 200

// errFeedbackRaceLost means another write created the row between our lookup and
// our insert. The unique index caught it.
var errFeedbackRaceLost = errors.New("feedback already exists for this interaction")

// ---------------------------------------------------------------------------
// Domain
//
// These functions hold the rules and talk only to the database, so the tests can
// exercise them without building a gin context or a JWT. The handlers below stay
// thin: authorize, validate, delegate.
// ---------------------------------------------------------------------------

// upsertAiFeedback saves the nutritionist's assessment of one interaction and
// returns the stored row, or nil when the feedback ceased to exist.
//
// A rating of nil with an empty comment is not an empty feedback, it is no
// feedback: the row is removed. That is what keeps "never rated" and "rated then
// cleared" indistinguishable, both in the database and on the patient's screen.
//
// Any successful edit resets read_at, so a correction the patient already saw
// lights their badge again.
func upsertAiFeedback(nutritionistID, historyID uint, rating *schemas.AiFeedbackRating, comment string, now time.Time) (*schemas.AiHistoryFeedback, error) {
	if rating == nil && comment == "" {
		if err := deleteAiFeedback(nutritionistID, historyID); err != nil {
			return nil, err
		}

		return nil, nil
	}

	var saved schemas.AiHistoryFeedback

	err := db.Transaction(func(tx *gorm.DB) error {
		var existing schemas.AiHistoryFeedback
		lookup := tx.Table(tables.AiHistoryFeedback).
			Where("ai_history_id = ? AND nutritionist_id = ?", historyID, nutritionistID).
			First(&existing).Error

		if errors.Is(lookup, gorm.ErrRecordNotFound) {
			created := schemas.AiHistoryFeedback{
				AiHistoryID:    historyID,
				NutritionistID: nutritionistID,
				Rating:         rating,
				Comment:        comment,
				CreatedAt:      now,
				UpdatedAt:      now,
			}

			// Two devices saving at once both pass the lookup above; the unique
			// index is what actually stops the second row from existing.
			if err := tx.Table(tables.AiHistoryFeedback).Create(&created).Error; err != nil {
				if errors.Is(err, gorm.ErrDuplicatedKey) {
					return errFeedbackRaceLost
				}
				return err
			}

			saved = created
			return nil
		}
		if lookup != nil {
			return lookup
		}

		// Rating lives in one column, so switching like to dislike is a single
		// assignment — there is no state where both are set.
		existing.Rating = rating
		existing.Comment = comment
		existing.UpdatedAt = now
		existing.ReadAt = nil

		if err := tx.Table(tables.AiHistoryFeedback).Save(&existing).Error; err != nil {
			return err
		}

		saved = existing
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &saved, nil
}

func deleteAiFeedback(nutritionistID, historyID uint) error {
	return db.Table(tables.AiHistoryFeedback).
		Where("ai_history_id = ? AND nutritionist_id = ?", historyID, nutritionistID).
		Delete(&schemas.AiHistoryFeedback{}).Error
}

// loadFeedbackByHistoryID indexes one nutritionist's feedback for the given
// interactions, so callers attach it in a single extra query instead of one per
// row.
func loadFeedbackByHistoryID(nutritionistID uint, historyIDs []uint) (map[uint]schemas.AiHistoryFeedback, error) {
	indexed := make(map[uint]schemas.AiHistoryFeedback, len(historyIDs))
	if len(historyIDs) == 0 {
		return indexed, nil
	}

	rows := make([]schemas.AiHistoryFeedback, 0)
	err := db.Table(tables.AiHistoryFeedback).
		Where("nutritionist_id = ? AND ai_history_id IN (?)", nutritionistID, historyIDs).
		Find(&rows).Error

	if err != nil {
		return nil, err
	}

	for _, row := range rows {
		indexed[row.AiHistoryID] = row
	}

	return indexed, nil
}

// patientUnreadScope narrows AiHistoryFeedback to the unread rows addressed to
// one patient. Feedback carries no user_id of its own — it reaches the patient
// through the interaction it comments on, hence the subquery.
//
// conn é o *gorm.DB de pacote ou uma transação: o chat marca feedback e
// mensagens como lidos juntos.
func patientUnreadScope(conn *gorm.DB, userID uint) *gorm.DB {
	return conn.Table(tables.AiHistoryFeedback).
		Where("read_at IS NULL").
		Where("ai_history_id IN (?)",
			conn.Table(tables.UserAiHistory).Select("id").Where("user_id = ?", userID))
}

func countPatientUnreadFeedback(userID uint) (int, error) {
	var unread int64
	if err := patientUnreadScope(db, userID).Count(&unread).Error; err != nil {
		return 0, err
	}

	return int(unread), nil
}

// markPatientFeedbackRead clears every unread feedback for one patient in a
// single statement — opening the screen is enough, no scrolling or per-item taps.
func markPatientFeedbackRead(userID uint, at time.Time) error {
	return markPatientFeedbackReadOn(db, userID, at)
}

func markPatientFeedbackReadOn(conn *gorm.DB, userID uint, at time.Time) error {
	return patientUnreadScope(conn, userID).Update("read_at", at).Error
}

// listPatientFeedbackEntries returns the patient's own interactions that received
// feedback, oldest first. Interactions without feedback are absent by
// construction: the join is an inner one.
func listPatientFeedbackEntries(userID uint) ([]AiHistoryEntry, error) {
	link, linked, err := findUserNutritionist(userID)
	if err != nil {
		return nil, err
	}

	// No nutritionist means no feedback can exist — unlinking deletes it.
	if !linked {
		return make([]AiHistoryEntry, 0), nil
	}

	return listFeedbackEntries(link.NutritionistID, userID)
}

// listFeedbackEntries returns the interactions of one patient that received
// feedback from one nutritionist, oldest first, with the feedback attached and
// Unread set from the patient's point of view. Callers must have checked the
// link: both the patient's own screen and the chat of either side use it.
func listFeedbackEntries(nutritionistID, userID uint) ([]AiHistoryEntry, error) {
	rows := make([]schemas.UserAiHistory, 0)
	err := db.Table(tables.UserAiHistory+" uah").
		Select("uah.*").
		Joins("JOIN "+tables.AiHistoryFeedback+" f ON f.ai_history_id = uah.id").
		Where("uah.user_id = ? AND f.nutritionist_id = ?", userID, nutritionistID).
		Order("uah.created_at ASC").
		Limit(aiFeedbackListLimit).
		Find(&rows).Error

	if err != nil {
		return nil, err
	}

	entries := make([]AiHistoryEntry, 0, len(rows))
	historyIDs := make([]uint, 0, len(rows))
	for _, row := range rows {
		entry, ok := mapAiHistoryRow(row)
		if !ok {
			continue
		}
		entries = append(entries, entry)
		historyIDs = append(historyIDs, row.ID)
	}

	feedbacks, err := loadFeedbackByHistoryID(nutritionistID, historyIDs)
	if err != nil {
		return nil, err
	}

	for i := range entries {
		feedback, found := feedbacks[entries[i].ID]
		if !found {
			continue
		}

		response := feedback.ToResponse()
		entries[i].Feedback = &response
		entries[i].Unread = feedback.ReadAt == nil
	}

	return entries, nil
}

// ---------------------------------------------------------------------------
// HTTP
// ---------------------------------------------------------------------------

func parseAiHistoryID(ctx *gin.Context) (uint, bool) {
	historyID, err := strconv.ParseUint(ctx.Param("historyId"), 10, 32)
	if err != nil || historyID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid ai history id")
		return 0, false
	}

	return uint(historyID), true
}

// authorizeFeedbackWrite runs both checks the write path needs: the patient is
// this nutritionist's, and the interaction really belongs to that patient.
//
// The second check is not redundant. Without it a nutritionist could pass the id
// of any interaction in the database alongside their own patient's id and comment
// on a stranger's history.
func authorizeFeedbackWrite(ctx *gin.Context) (key chat.PairKey, historyID uint, ok bool) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return chat.PairKey{}, 0, false
	}

	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return chat.PairKey{}, 0, false
	}

	historyID, ok = parseAiHistoryID(ctx)
	if !ok {
		return chat.PairKey{}, 0, false
	}

	var row schemas.UserAiHistory
	err := db.Table(tables.UserAiHistory).
		Where("id = ? AND user_id = ?", historyID, patientID).
		First(&row).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		sendError(ctx, http.StatusNotFound, "ai history not found")
		return chat.PairKey{}, 0, false
	}
	if err != nil {
		logger.Errorf("error loading ai history (id=%d): %v", historyID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading ai history")
		return chat.PairKey{}, 0, false
	}

	return chat.PairKey{NutritionistID: nutritionist.ID, PatientID: patientID}, historyID, true
}

// UpsertAiHistoryFeedbackHandler saves the nutritionist's assessment of one AI
// interaction. It is a PUT because the result is always exactly one row: sending
// it again updates, never duplicates.
func UpsertAiHistoryFeedbackHandler(ctx *gin.Context) {
	key, historyID, ok := authorizeFeedbackWrite(ctx)
	if !ok {
		return
	}

	var request schemas.AiFeedbackUpsertRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if request.Rating != nil && !request.Rating.IsValid() {
		sendError(ctx, http.StatusBadRequest, "invalid rating")
		return
	}

	// Trailing spaces do not count as a comment, so a whitespace-only string is
	// the same as an empty one.
	comment := strings.TrimSpace(request.Comment)
	if len([]rune(comment)) > schemas.AiFeedbackMaxCommentLength {
		sendError(ctx, http.StatusBadRequest, "comment is too long")
		return
	}

	feedback, err := upsertAiFeedback(key.NutritionistID, historyID, request.Rating, comment, services.GetCurrentTime())
	if err != nil {
		if errors.Is(err, errFeedbackRaceLost) {
			sendError(ctx, http.StatusConflict, err.Error())
			return
		}

		logger.Errorf("error saving ai feedback (history=%d): %v", historyID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error saving feedback")
		return
	}

	// O feedback aparece no chat dos dois lados: quem estiver com ele aberto
	// recarrega a timeline.
	chatHub.Publish(key)

	if feedback == nil {
		sendSuccess(ctx, nil)
		return
	}

	sendSuccess(ctx, feedback.ToResponse())
}

// DeleteAiHistoryFeedbackHandler removes the nutritionist's feedback. The
// interaction goes back to looking untouched, and it leaves the patient's screen.
func DeleteAiHistoryFeedbackHandler(ctx *gin.Context) {
	key, historyID, ok := authorizeFeedbackWrite(ctx)
	if !ok {
		return
	}

	if err := deleteAiFeedback(key.NutritionistID, historyID); err != nil {
		logger.Errorf("error deleting ai feedback (history=%d): %v", historyID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error deleting feedback")
		return
	}

	chatHub.Publish(key)

	sendSuccess(ctx, gin.H{"message": "feedback deleted"})
}
