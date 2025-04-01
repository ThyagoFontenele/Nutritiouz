package handler

import (
	"github.com/ThyagoFontenele/Healthy/config"
	"github.com/ThyagoFontenele/Healthy/schemas"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	logger *config.Logger
	db     *gorm.DB
)

func InitializeHandler() {
	logger = config.GetLogger("handler")
	db = config.GetDB()
}

func GetAuthedUser(ctx *gin.Context) schemas.UserResponse {
	user, _ := ctx.Get("user")
	userData, _ := user.(schemas.UserResponse)

	return userData
}
