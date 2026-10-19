package handler

import (
	"encoding/json"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

func saveAIHistory(userID uint, t schemas.AIHistoryType, input any, userContext any, output any) {
	inputJSON, err := json.Marshal(input)
	if err != nil {
		logger.Errorf("ai history: marshal input: %v", err)
		return
	}
	contextJSON, err := json.Marshal(userContext)
	if err != nil {
		logger.Errorf("ai history: marshal user_context: %v", err)
		return
	}
	outputJSON, err := json.Marshal(output)
	if err != nil {
		logger.Errorf("ai history: marshal output: %v", err)
		return
	}

	row := schemas.UserAiHistory{
		UserID:      userID,
		Type:        t,
		Input:       string(inputJSON),
		UserContext: string(contextJSON),
		Output:      string(outputJSON),
		CreatedAt:   time.Now().UTC(),
	}

	if err := db.Table(tables.UserAiHistory).Create(&row).Error; err != nil {
		logger.Errorf("ai history: insert failed (user=%d type=%d): %v", userID, t, err)
		return
	}

	// A interação nova vira badge na listagem e na aba Histórico de IA do
	// nutricionista, se ele estiver com alguma dessas telas aberta.
	notifyPatientActivity(userID)
}
