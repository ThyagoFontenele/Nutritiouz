package handler

import (
	"net/http"

	"github.com/ThyagoFontenele/Nutritiouz/ai"
	"github.com/gin-gonic/gin"
)

func SubstitutionHandler(ctx *gin.Context) {
	var payload map[string]any
	if err := ctx.ShouldBindJSON(&payload); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
		return
	}
	client := ai.NewClient("gpt-4.1-mini")

	contextJSON := ai.SerializeContext(payload)
	messages := ai.BuildMessages(contextJSON)

	result, err := ai.Retry(ctx, 3, func() (string, error) {
		return client.Call(ctx, messages)
	})

	if err != nil {
		sendError(ctx, http.StatusInternalServerError, "AI service unavailable")
		return
	}

	sendSuccess(ctx, "show-substitution", result)
}
