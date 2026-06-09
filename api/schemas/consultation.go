package schemas

import "time"

type Consultation struct {
	ID               uint               `json:"id"`
	NutritionistID   uint               `json:"nutritionistId"`
	PatientID        uint               `json:"patientId"`
	Status           ConsultationStatus `json:"status"`
	Title            string             `json:"title"`
	Notes            string             `json:"notes"`
	Observations     string             `json:"observations"`
	NextSteps        string             `json:"nextSteps"        gorm:"column:next_steps"`
	Weight           int                `json:"weight"`
	Measurements     string             `json:"measurements"`
	AISummary        string             `json:"aiSummary"        gorm:"column:ai_summary"`
	ConsultationDate time.Time          `json:"consultationDate" gorm:"column:consultation_date"`
	CreatedAt        time.Time          `json:"createdAt"`
}

type ConsultationResponse struct {
	ID               uint               `json:"id"`
	NutritionistID   uint               `json:"nutritionistId"`
	PatientID        uint               `json:"patientId"`
	Status           ConsultationStatus `json:"status"`
	Title            string             `json:"title"`
	Notes            string             `json:"notes"`
	Observations     string             `json:"observations"`
	NextSteps        string             `json:"nextSteps"`
	Weight           int                `json:"weight"`
	Measurements     string             `json:"measurements"`
	AISummary        string             `json:"aiSummary"`
	ConsultationDate time.Time          `json:"consultationDate"`
	CreatedAt        time.Time          `json:"createdAt"`
}

func (c *Consultation) ToResponse() ConsultationResponse {
	return ConsultationResponse{
		ID:               c.ID,
		NutritionistID:   c.NutritionistID,
		PatientID:        c.PatientID,
		Status:           c.Status,
		Title:            c.Title,
		Notes:            c.Notes,
		Observations:     c.Observations,
		NextSteps:        c.NextSteps,
		Weight:           c.Weight,
		Measurements:     c.Measurements,
		AISummary:        c.AISummary,
		ConsultationDate: c.ConsultationDate,
		CreatedAt:        c.CreatedAt,
	}
}

// ConsultationListItem is a lightweight projection for the history list. It
// omits the heavy text fields (notes, observations, ai_summary).
type ConsultationListItem struct {
	ID               uint               `json:"id"`
	Title            string             `json:"title"`
	Status           ConsultationStatus `json:"status"`
	Weight           int                `json:"weight"`
	HasSummary       bool               `json:"hasSummary"`
	ConsultationDate time.Time          `json:"consultationDate"`
	CreatedAt        time.Time          `json:"createdAt"`
}

// ConsultationUpsertRequest is the payload for create/update/finalize.
type ConsultationUpsertRequest struct {
	Title            string     `json:"title"`
	Notes            string     `json:"notes"`
	Observations     string     `json:"observations"`
	NextSteps        string     `json:"nextSteps"`
	Weight           int        `json:"weight"`
	Measurements     string     `json:"measurements"`
	ConsultationDate *time.Time `json:"consultationDate"`
}

// ConsultationSummaryCard is the response for the "general summary" card shown
// above the patient tabs. consultationId is null when there is no finished
// consultation yet.
type ConsultationSummaryCard struct {
	Summary          string     `json:"summary"`
	ConsultationID   *uint      `json:"consultationId"`
	Title            string     `json:"title"`
	ConsultationDate *time.Time `json:"consultationDate"`
}
