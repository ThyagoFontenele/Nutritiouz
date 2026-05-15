package schemas

import "time"

type UserAiHistory struct {
	ID          uint          `json:"id"`
	UserID      uint          `json:"userId"`
	Type        AIHistoryType `json:"type"        gorm:"column:type"`
	Input       string        `json:"input"`
	UserContext string        `json:"userContext" gorm:"column:user_context"`
	Output      string        `json:"output"`
	CreatedAt   time.Time     `json:"createdAt"`
}
