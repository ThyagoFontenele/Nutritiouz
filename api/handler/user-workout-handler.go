package handler

import (
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Healthy/db"
	"github.com/ThyagoFontenele/Healthy/schemas"
	"github.com/ThyagoFontenele/Healthy/validators"
	"github.com/gin-gonic/gin"
)

func CreateWorkoutHandler(ctx *gin.Context) {
	request := validators.SaveUserWorkoutRequest{}

	ctx.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	user, _ := ctx.Get("user")
	userData, _ := user.(schemas.UserResponse)

	workout := schemas.UserWorkout{
		Title:       request.Title,
		Description: request.Description,
		Repetitions: request.Repetitions,
		Series:      request.Series,
		Sort:        request.Sort,
		CreatedBy:   userData.ID,
		CreatedAt:   time.Now().UTC(),
	}

	if err := db.Table(tables.UserWorkout).Create(&workout).Error; err != nil {
		logger.Errorf("error creating user: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating workout on database")
		return
	}

	sendSuccess(ctx, "create-user", workout.ToResponse())
}
