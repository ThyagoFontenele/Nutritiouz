package handler

import (
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
)

func ShowSessionInfoHandler(ctx *gin.Context) {
	now := services.GetCurrentTime()
	if nutritionist, exists := ctx.Get("nutritionist"); exists {
		sendSuccess(ctx, gin.H{"nutritionist": nutritionist, "role": "nutritionist", "today": now})
		return
	}

	if user, exists := ctx.Get("user"); exists {
		sendSuccess(ctx, gin.H{"user": user, "role": "user", "today": now})
		return
	}

	sendSuccess(ctx, gin.H{"today": now})
}
