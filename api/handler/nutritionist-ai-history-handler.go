package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
)

// AiHistoryFoodItem is the normalized representation of a single food entry
// returned by any of the AI features (suggestion, replacement, calorie swap,
// photo and text meal logging).
type AiHistoryFoodItem struct {
	Name     string  `json:"name"`
	Weight   float64 `json:"weight,omitempty"`
	Calories float64 `json:"calories,omitempty"`
	Protein  float64 `json:"protein,omitempty"`
	Carbs    float64 `json:"carbs,omitempty"`
	Fats     float64 `json:"fats,omitempty"`
	Reason   string  `json:"reason,omitempty"`
}

// AiHistoryEntry is a normalized view of a UserAiHistory row. The AI output of
// all three types collapses into {explanation, items[]}; the request keeps its
// per-type shape so the frontend can render it differently based on Type.
//
// The same struct serves both profiles — that is what lets the two screens share
// one component to render the interaction block. Feedback is nil when the
// nutritionist has not assessed the interaction yet.
//
// Unread is only ever set on the patient's own listing. It carries omitempty so
// it never reaches the nutritionist, who does not get to see whether the patient
// has opened the feedback.
type AiHistoryEntry struct {
	ID          uint                               `json:"id"`
	Type        schemas.AIHistoryType              `json:"type"`
	CreatedAt   time.Time                          `json:"createdAt"`
	Explanation string                             `json:"explanation"`
	Items       []AiHistoryFoodItem                `json:"items"`
	Request     any                                `json:"request"`
	Feedback    *schemas.AiHistoryFeedbackResponse `json:"feedback,omitempty"`
	// ChosenItemIndex is the position in Items the patient picked, only ever set
	// on food replacements. Nil when nothing was chosen.
	ChosenItemIndex *int `json:"chosenItemIndex,omitempty"`
	Unread          bool `json:"unread,omitempty"`
}

// Output envelopes as stored today by each AI handler.
type aiSuggestionOutput struct {
	Suggestion  AiHistoryFoodItem `json:"suggestion"`
	Explanation string            `json:"explanation"`
}

type aiReplaceOutput struct {
	Substitutions []AiHistoryFoodItem `json:"substitutions"`
	Explanation   string              `json:"explanation"`
}

type aiCalorieEquivOutput struct {
	Result      AiHistoryFoodItem `json:"result"`
	Explanation string            `json:"explanation"`
}

// aiFoodBatchOutput is the photo/text analysis as the patient received it
// (FoodPhotoResponse, without the draft id).
type aiFoodBatchOutput struct {
	Foods       []AiHistoryFoodItem `json:"foods"`
	Explanation string              `json:"explanation"`
}

func ListPatientAiHistoryHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || patientID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid patient id")
		return
	}

	// Verify the patient belongs to this nutritionist
	var np schemas.NutritionistPatient
	if err := db.Table(tables.NutritionistPatient).
		Where("nutritionist_id = ? AND user_id = ?", nutritionist.ID, patientID).
		First(&np).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var rows []schemas.UserAiHistory
	if err := db.Table(tables.UserAiHistory).
		Where("user_id = ?", patientID).
		Order("created_at DESC").
		Limit(200).
		Find(&rows).Error; err != nil {
		logger.Errorf("error listing ai history (user=%d): %v", patientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing ai history")
		return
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

	// Attach what this nutritionist already saved, so reopening the screen shows
	// the persisted state instead of a blank slate.
	feedbacks, err := loadFeedbackByHistoryID(nutritionist.ID, historyIDs)
	if err != nil {
		logger.Errorf("error loading ai feedback (nutritionist=%d): %v", nutritionist.ID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing ai history")
		return
	}

	for i := range entries {
		if feedback, found := feedbacks[entries[i].ID]; found {
			response := feedback.ToResponse()
			entries[i].Feedback = &response
		}
	}

	sendSuccess(ctx, entries)
}

// mapAiHistoryRow parses the stored input/output JSON into a normalized entry.
// Rows whose output cannot be parsed for their declared type are skipped.
func mapAiHistoryRow(row schemas.UserAiHistory) (AiHistoryEntry, bool) {
	entry := AiHistoryEntry{
		ID:        row.ID,
		Type:      row.Type,
		CreatedAt: row.CreatedAt,
		Items:     []AiHistoryFoodItem{},
	}

	// The request keeps its per-type shape; the frontend renders it by Type.
	var request any
	if err := json.Unmarshal([]byte(row.Input), &request); err != nil {
		logger.Errorf("ai history: parse input (id=%d type=%d): %v", row.ID, row.Type, err)
	} else {
		entry.Request = request
	}

	switch row.Type {
	case schemas.AIHistoryFoodSuggestion:
		var out aiSuggestionOutput
		if err := json.Unmarshal([]byte(row.Output), &out); err != nil {
			logger.Errorf("ai history: parse output (id=%d type=suggestion): %v", row.ID, err)
			return AiHistoryEntry{}, false
		}
		entry.Explanation = out.Explanation
		entry.Items = []AiHistoryFoodItem{out.Suggestion}

	case schemas.AIHistoryFoodReplace:
		var out aiReplaceOutput
		if err := json.Unmarshal([]byte(row.Output), &out); err != nil {
			logger.Errorf("ai history: parse output (id=%d type=replace): %v", row.ID, err)
			return AiHistoryEntry{}, false
		}
		entry.Explanation = out.Explanation
		entry.Items = out.Substitutions
		if idx := row.ChosenItemIndex; idx != nil && *idx >= 0 && *idx < len(out.Substitutions) {
			entry.ChosenItemIndex = idx
		}

	case schemas.AIHistoryFoodCalorieEquiv:
		var out aiCalorieEquivOutput
		if err := json.Unmarshal([]byte(row.Output), &out); err != nil {
			logger.Errorf("ai history: parse output (id=%d type=calorie-equiv): %v", row.ID, err)
			return AiHistoryEntry{}, false
		}
		entry.Explanation = out.Explanation
		entry.Items = []AiHistoryFoodItem{out.Result}

	case schemas.AIHistoryFoodPhoto, schemas.AIHistoryFoodText:
		// The request carries the description (text only), where the patient
		// registered it and what was saved after the review.
		var out aiFoodBatchOutput
		if err := json.Unmarshal([]byte(row.Output), &out); err != nil {
			logger.Errorf("ai history: parse output (id=%d type=food-batch): %v", row.ID, err)
			return AiHistoryEntry{}, false
		}
		entry.Explanation = out.Explanation
		if out.Foods != nil {
			entry.Items = out.Foods
		} else {
			// Formato da primeira versão do registro por foto, que gravava o
			// prato inteiro como um só alimento, sem a lista.
			var legacy AiHistoryFoodItem
			if err := json.Unmarshal([]byte(row.Output), &legacy); err == nil && legacy.Name != "" {
				entry.Items = []AiHistoryFoodItem{legacy}
			}
		}

	default:
		logger.Errorf("ai history: unknown type (id=%d type=%d)", row.ID, row.Type)
		return AiHistoryEntry{}, false
	}

	return entry, true
}
