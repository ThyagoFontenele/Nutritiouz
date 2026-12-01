package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/ThyagoFontenele/Nutritiouz/ai"
	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// verifyPatientOwnership reports whether the given patient is assigned to the
// given nutritionist (via the NutritionistPatient bridge table).
func verifyPatientOwnership(nutritionistID, patientID uint) bool {
	var np schemas.NutritionistPatient
	err := db.Table(tables.NutritionistPatient).
		Where("nutritionist_id = ? AND user_id = ?", nutritionistID, patientID).
		First(&np).Error
	return err == nil
}

// parsePatientID parses the :id route param. It writes an error response and
// returns ok=false when the id is invalid.
func parsePatientID(ctx *gin.Context) (uint, bool) {
	patientID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || patientID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid patient id")
		return 0, false
	}
	return uint(patientID), true
}

func parseConsultationID(ctx *gin.Context) (uint, bool) {
	consultationID, err := strconv.ParseUint(ctx.Param("consultationId"), 10, 32)
	if err != nil || consultationID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid consultation id")
		return 0, false
	}
	return uint(consultationID), true
}

func ListPatientConsultationsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var rows []schemas.Consultation
	if err := db.Table(tables.Consultation).
		Where("nutritionist_id = ? AND patient_id = ?", nutritionist.ID, patientID).
		Order("consultation_date DESC, id DESC").
		Limit(200).
		Find(&rows).Error; err != nil {
		logger.Errorf("error listing consultations (patient=%d): %v", patientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing consultations")
		return
	}

	items := make([]schemas.ConsultationListItem, len(rows))
	for i, row := range rows {
		items[i] = schemas.ConsultationListItem{
			ID:               row.ID,
			Title:            row.Title,
			Status:           row.Status,
			Weight:           row.Weight,
			HasSummary:       row.AISummary != "",
			ConsultationDate: row.ConsultationDate,
			CreatedAt:        row.CreatedAt,
		}
	}

	sendSuccess(ctx, items)
}

func GetConsultationHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	consultationID, ok := parseConsultationID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	consultation, err := loadConsultation(nutritionist.ID, patientID, consultationID)
	if err != nil {
		sendError(ctx, http.StatusNotFound, "consultation not found")
		return
	}

	sendSuccess(ctx, consultation.ToResponse())
}

func CreateConsultationHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var request schemas.ConsultationUpsertRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}
	if request.Title == "" {
		sendError(ctx, http.StatusBadRequest, "title is required")
		return
	}

	now := services.GetCurrentTime()
	consultationDate := now
	if request.ConsultationDate != nil {
		consultationDate = *request.ConsultationDate
	}

	consultation := schemas.Consultation{
		NutritionistID:   nutritionist.ID,
		PatientID:        patientID,
		Status:           schemas.ConsultationInProgress,
		Title:            request.Title,
		Notes:            request.Notes,
		Observations:     request.Observations,
		NextSteps:        request.NextSteps,
		Weight:           request.Weight,
		Measurements:     request.Measurements,
		ConsultationDate: consultationDate,
		CreatedAt:        now,
	}

	if err := db.Table(tables.Consultation).Create(&consultation).Error; err != nil {
		logger.Errorf("error creating consultation (patient=%d): %v", patientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating consultation")
		return
	}

	sendSuccess(ctx, consultation.ToResponse())
}

func UpdateConsultationHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	consultationID, ok := parseConsultationID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	consultation, err := loadConsultation(nutritionist.ID, patientID, consultationID)
	if err != nil {
		sendError(ctx, http.StatusNotFound, "consultation not found")
		return
	}
	if consultation.Status == schemas.ConsultationFinished {
		sendError(ctx, http.StatusConflict, "consultation already finalized")
		return
	}

	var request schemas.ConsultationUpsertRequest
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}
	if request.Title == "" {
		sendError(ctx, http.StatusBadRequest, "title is required")
		return
	}

	applyConsultationFields(&consultation, request)

	if err := db.Table(tables.Consultation).Save(&consultation).Error; err != nil {
		logger.Errorf("error updating consultation (id=%d): %v", consultationID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error updating consultation")
		return
	}

	sendSuccess(ctx, consultation.ToResponse())
}

func FinalizeConsultationHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	consultationID, ok := parseConsultationID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	consultation, err := loadConsultation(nutritionist.ID, patientID, consultationID)
	if err != nil {
		sendError(ctx, http.StatusNotFound, "consultation not found")
		return
	}
	if consultation.Status == schemas.ConsultationFinished {
		sendError(ctx, http.StatusConflict, "consultation already finalized")
		return
	}

	// Apply optional last-second edits sent together with finalize.
	var request schemas.ConsultationUpsertRequest
	if err := ctx.ShouldBindJSON(&request); err == nil && request.Title != "" {
		applyConsultationFields(&consultation, request)
	}

	consultation.Status = schemas.ConsultationFinished
	consultation.AISummary = generateConsultationSummary(ctx, nutritionist.ID, patientID, consultation)

	if err := db.Table(tables.Consultation).Save(&consultation).Error; err != nil {
		logger.Errorf("error finalizing consultation (id=%d): %v", consultationID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error finalizing consultation")
		return
	}

	sendSuccess(ctx, consultation.ToResponse())
}

func GetLatestConsultationSummaryHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var latest schemas.Consultation
	err := db.Table(tables.Consultation).
		Where("nutritionist_id = ? AND patient_id = ? AND status = ?",
			nutritionist.ID, patientID, schemas.ConsultationFinished).
		Order("consultation_date DESC, id DESC").
		First(&latest).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		sendSuccess(ctx, schemas.ConsultationSummaryCard{})
		return
	}
	if err != nil {
		logger.Errorf("error loading latest consultation summary (patient=%d): %v", patientID, err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading consultation summary")
		return
	}

	sendSuccess(ctx, schemas.ConsultationSummaryCard{
		Summary:          latest.AISummary,
		ConsultationID:   &latest.ID,
		Title:            latest.Title,
		ConsultationDate: &latest.ConsultationDate,
	})
}

// loadConsultation fetches a consultation scoped to the nutritionist+patient.
func loadConsultation(nutritionistID, patientID, consultationID uint) (schemas.Consultation, error) {
	var consultation schemas.Consultation
	err := db.Table(tables.Consultation).
		Where("id = ? AND nutritionist_id = ? AND patient_id = ?", consultationID, nutritionistID, patientID).
		First(&consultation).Error
	return consultation, err
}

// applyConsultationFields copies the editable fields from a request onto a
// consultation. ConsultationDate is only overwritten when provided.
func applyConsultationFields(consultation *schemas.Consultation, request schemas.ConsultationUpsertRequest) {
	consultation.Title = request.Title
	consultation.Notes = request.Notes
	consultation.Observations = request.Observations
	consultation.NextSteps = request.NextSteps
	consultation.Weight = request.Weight
	consultation.Measurements = request.Measurements
	if request.ConsultationDate != nil {
		consultation.ConsultationDate = *request.ConsultationDate
	}
}

// generateConsultationSummary builds the AI summary for a consultation, chaining
// the previous finished consultation's summary as context. On any AI failure it
// logs and returns "" so finalization is never blocked by the provider.
func generateConsultationSummary(reqCtx context.Context, nutritionistID, patientID uint, current schemas.Consultation) string {
	prevSummary := ""
	var prev schemas.Consultation
	prevErr := db.Table(tables.Consultation).
		Where("nutritionist_id = ? AND patient_id = ? AND status = ? AND id <> ?",
			nutritionistID, patientID, schemas.ConsultationFinished, current.ID).
		Order("consultation_date DESC, id DESC").
		First(&prev).Error
	if prevErr == nil {
		prevSummary = prev.AISummary
	} else if !errors.Is(prevErr, gorm.ErrRecordNotFound) {
		logger.Errorf("error loading previous consultation summary (patient=%d): %v", patientID, prevErr.Error())
	}

	aiContext := map[string]any{
		"current_consultation": map[string]any{
			"title":        current.Title,
			"notes":        current.Notes,
			"observations": current.Observations,
			"next_steps":   current.NextSteps,
			"weight_kg":    current.Weight,
			"measurements": current.Measurements,
			"date":         current.ConsultationDate,
		},
		"previous_summary": prevSummary,
	}

	client := ai.NewClient(ai.ChatModel)
	contextJSON := ai.SerializeContext(aiContext)
	messages := ai.BuildMessagesConsultationSummary(contextJSON)

	result, err := ai.Retry(reqCtx, 3, func() (string, error) {
		return client.CallWithMaxTokens(reqCtx, messages, 700)
	})
	logAIMetrics("consultation-summary", client.Metrics())
	if err != nil {
		logger.Errorf("error generating consultation summary (id=%d): %v", current.ID, err.Error())
		return ""
	}

	var parsed struct {
		Summary string `json:"summary"`
	}
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		logger.Errorf("error parsing consultation summary (id=%d): %v", current.ID, err.Error())
		return ""
	}

	return parsed.Summary
}
