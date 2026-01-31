package handler

import (
	"encoding/json"
	"net/http"

	"github.com/ThyagoFontenele/Nutritiouz/ai"
	"github.com/gin-gonic/gin"
)

func GetFoodMacroHandler(ctx *gin.Context) {
	var payload map[string]any
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	client := ai.NewClient("gpt-4.1-mini")

	contextJSON := ai.SerializeContext(payload)
	messages := ai.BuildMessagesFoodMacro(contextJSON)

	result, err := ai.Retry(ctx, 3, func() (string, error) {
		return client.Call(ctx, messages)
	})

	if err != nil {
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	var parsed interface{}
	if err := json.Unmarshal([]byte(result), &parsed); err != nil {
		// Se a IA não retornou JSON válido, responda erro genérico
		sendError(ctx, http.StatusInternalServerError, "Invalid AI response format")
		return
	}

	sendSuccess(ctx, parsed)
}
