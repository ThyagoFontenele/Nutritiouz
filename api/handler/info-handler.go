package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

func ShowSessionInfoHandler(ctx *gin.Context) {
	if nutritionist, exists := ctx.Get("nutritionist"); exists {
		sendSuccess(ctx, gin.H{"nutritionist": nutritionist, "role": "nutritionist", "today": time.Now().UTC()})
		return
	}

	if user, exists := ctx.Get("user"); exists {
		sendSuccess(ctx, gin.H{"user": user, "role": "user", "today": time.Now().UTC()})
		return
	}

	sendSuccess(ctx, gin.H{"today": time.Now().UTC()})
}
