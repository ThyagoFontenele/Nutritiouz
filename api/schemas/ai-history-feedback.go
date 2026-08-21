package schemas

import "time"

// AiFeedbackMaxCommentLength caps the free-text comment. Line breaks are allowed;
// the frontend renders the text as-is (no HTML, no markdown).
const AiFeedbackMaxCommentLength = 1000

// AiHistoryFeedback is the nutritionist's assessment of one AI interaction the
// patient had.
//
// Rating and Comment are each optional, but a row with neither is not a valid
// feedback: the handler deletes it instead of storing an empty one, so "never
// rated" and "rated then cleared" are indistinguishable in the database.
//
// ReadAt is the whole read-state mechanism. It lives on this row rather than in a
// separate table because there is exactly one possible reader (a patient has at
// most one nutritionist, so an interaction has at most one feedback). Editing the
// feedback resets it to NULL, which is what makes the patient's badge come back.
type AiHistoryFeedback struct {
	ID             uint              `json:"id"`
	AiHistoryID    uint              `json:"aiHistoryId"    gorm:"column:ai_history_id"`
	NutritionistID uint              `json:"nutritionistId" gorm:"column:nutritionist_id"`
	Rating         *AiFeedbackRating `json:"rating"`
	Comment        string            `json:"comment"`
	ReadAt         *time.Time        `json:"readAt"         gorm:"column:read_at"`
	CreatedAt      time.Time         `json:"createdAt"`
	// autoUpdateTime:false porque o GORM gerencia sozinho campos chamados
	// UpdatedAt e sobrescreveria o valor com time.Now() local. Aqui o horário
	// vem de services.GetCurrentTime(), em UTC, como todos os outros do projeto.
	UpdatedAt time.Time `json:"updatedAt" gorm:"column:updated_at;autoUpdateTime:false"`
}

// AiHistoryFeedbackResponse is the feedback as both profiles see it.
//
// Read state is deliberately absent: the nutritionist does not get to know
// whether the patient has opened it. The patient's own unread flag travels on the
// history entry, not in here.
type AiHistoryFeedbackResponse struct {
	Rating    *AiFeedbackRating `json:"rating"`
	Comment   string            `json:"comment"`
	UpdatedAt time.Time         `json:"updatedAt"`
}

// AiFeedbackUpsertRequest is the payload the nutritionist sends. Both fields are
// optional and sending neither removes the feedback entirely.
type AiFeedbackUpsertRequest struct {
	Rating  *AiFeedbackRating `json:"rating"`
	Comment string            `json:"comment"`
}

// AiFeedbackUnreadResponse drives the patient's toolbar. HasNutritionist is
// bundled here so the app can decide whether to render the icon at all without a
// second round trip on startup.
type AiFeedbackUnreadResponse struct {
	HasNutritionist bool `json:"hasNutritionist"`
	UnreadCount     int  `json:"unreadCount"`
}

func (f *AiHistoryFeedback) ToResponse() AiHistoryFeedbackResponse {
	return AiHistoryFeedbackResponse{
		Rating:    f.Rating,
		Comment:   f.Comment,
		UpdatedAt: f.UpdatedAt,
	}
}
