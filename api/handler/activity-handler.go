package handler

import (
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Healthy/db"
	"github.com/ThyagoFontenele/Healthy/schemas"
	"github.com/ThyagoFontenele/Healthy/validators"
	"github.com/gin-gonic/gin"
)

func CreateActivityHandler(ctx *gin.Context) {
	activity, err := GetActivityRequest(ctx)

	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.Table(tables.Activity).Create(&activity).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating on database")
		return
	}

	sendSuccess(ctx, "create", activity)
}

func GetActivityRequest(ctx *gin.Context) (schemas.Activity, error) {
	request := validators.SaveActivityRequest{}
	ctx.BindJSON(&request)

	activity := schemas.Activity{}

	if err := request.Validate(); err != nil {

		return activity, err
	}

	activity.Title = request.Title
	activity.Description = request.Description
	activity.Series = request.Series
	activity.Repetitions = request.Repetitions
	activity.CreatedBy = GetAuthedUser(ctx).ID
	activity.CreatedAt = time.Now().UTC()

	return activity, nil
}
