package handler

import (
	"time"

	"github.com/gin-gonic/gin"
)

func ShowSessionInfoHandler(ctx *gin.Context) {
	if user, exists := ctx.Get("user"); exists {
		sendSuccess(ctx, gin.H{"user": user, "today": time.Now().UTC()})
		return
	}

	sendSuccess(ctx, gin.H{"today": time.Now().UTC()})
}
