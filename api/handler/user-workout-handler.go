package handler

import (
	"net/http"
	"strconv"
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
		Sort:        request.Sort,
		CreatedBy:   userData.ID,
		CreatedAt:   time.Now().UTC(),
	}

	if err := db.Table(tables.UserWorkout).Create(&workout).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating workout on database")
		return
	}

	sendSuccess(ctx, "create", workout)
}

func CreateWorkoutActivityHandler(ctx *gin.Context) {
	id, parseErr := strconv.Atoi(ctx.Param("id"))

	if parseErr != nil {
		sendError(ctx, http.StatusInternalServerError, "id param is incorrect")
		return
	}

	userWorkout := schemas.UserWorkout{}

	if err := db.Table(tables.UserWorkout).First(&userWorkout, id).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "workout not found")
		return
	}

	activity, err := GetActivityRequest(ctx)

	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := db.Table(tables.Activity).Create(&activity).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating activity on database")
		return
	}

	workoutActivity := schemas.WorkoutActivity{
		WorkoutId:  userWorkout.ID,
		ActivityId: activity.ID,
		Sort:       0,
	}

	if err := db.Table(tables.WorkoutActivities).Create(&workoutActivity).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating workout activity on database")
		return
	}

	sendSuccess(ctx, "create", activity)
}

func AddWorkoutActivityHandler(ctx *gin.Context) {
	request := schemas.WorkoutActivity{}

	ctx.BindJSON(&request)

	activity := schemas.Activity{}
	userWorkout := schemas.UserWorkout{}

	if err := db.Table(tables.Activity).First(&activity, request.ActivityId).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "activity not found")
		return
	}

	if GetAuthedUser(ctx).ID != activity.CreatedBy {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := db.Table(tables.UserWorkout).First(&userWorkout, request.WorkoutId).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "workout not found")
		return
	}

	if activity.CreatedBy != userWorkout.CreatedBy {
		sendError(ctx, http.StatusUnauthorized, "unauthorized")
		return
	}

	if err := db.Table(tables.WorkoutActivities).Create(&request).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating workout activity on database")
		return
	}

	sendSuccess(ctx, "create", request)
}
