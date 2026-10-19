package schemas

import "time"

type NutritionistPatient struct {
	NutritionistID uint      `json:"nutritionistId"`
	UserID         uint      `json:"userId"`
	CreatedAt      time.Time `json:"createdAt"`
	// AiHistorySeenAt é a última vez que o nutricionista abriu a aba Histórico
	// de IA do paciente; nil = nunca abriu.
	AiHistorySeenAt *time.Time `json:"aiHistorySeenAt" gorm:"column:ai_history_seen_at"`
}
