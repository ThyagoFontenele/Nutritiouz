package schemas

import "time"

type UserAiHistory struct {
	ID          uint          `json:"id"`
	UserID      uint          `json:"userId"`
	Type        AIHistoryType `json:"type"        gorm:"column:type"`
	Input       string        `json:"input"`
	UserContext string        `json:"userContext" gorm:"column:user_context"`
	Output      string        `json:"output"`
	// Índice (base 0) do item da resposta que o paciente escolheu, na ordem em
	// que a IA devolveu. Só a substituição grava isso; NULL = nenhum escolhido.
	ChosenItemIndex *int `json:"chosenItemIndex" gorm:"column:chosen_item_index"`
	AiCallMetrics   `gorm:"embedded"`
	CreatedAt       time.Time `json:"createdAt"`
}
