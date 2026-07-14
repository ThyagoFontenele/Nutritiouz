package handler

import (
	"net/http"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func CreateNutritionistHandler(ctx *gin.Context) {
	request := validators.SaveNutritionistRequest{}

	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid payload")
		return
	}

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	var existingNutritionist schemas.Nutritionist
	if err := db.Table(tables.Nutritionist).Where("email = ?", request.Email).First(&existingNutritionist).Error; err == nil {
		sendError(ctx, http.StatusBadRequest, "this email is already registered")
		return
	}

	var existingUser schemas.User
	if err := db.Table(tables.User).Where("email = ?", request.Email).First(&existingUser).Error; err == nil {
		sendError(ctx, http.StatusBadRequest, "this email is already registered")
		return
	}

	hash, cryptErr := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if cryptErr != nil {
		logger.Errorf("error hashing password: %v", cryptErr.Error())
		sendError(ctx, http.StatusInternalServerError, "internal error")
		return
	}

	nutritionist := schemas.Nutritionist{
		Name:      request.Name,
		Email:     request.Email,
		Password:  string(hash),
		Phone:     request.Phone,
		CRN:       request.CRN,
		CreatedAt: services.GetCurrentTime(),
	}

	if err := db.Table(tables.Nutritionist).Create(&nutritionist).Error; err != nil {
		logger.Errorf("error creating nutritionist: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating on database")
		return
	}

	sendSuccess(ctx, nutritionist.ToResponse())
}
