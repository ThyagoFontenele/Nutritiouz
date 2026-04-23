package handler

import (
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func CreateUserHandler(ctx *gin.Context) {
	request := validators.SaveUserRequest{}

	ctx.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	var existingUser schemas.User

	if err := db.Table(tables.User).Where("email = ?", request.Email).First(&existingUser).Error; err == nil {
		sendError(ctx, http.StatusBadRequest, "this email already registered")
		return
	}

	hash, cryptErr := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

	if cryptErr != nil {
		logger.Errorf("error hashing password: %v", cryptErr.Error())
		sendError(ctx, http.StatusInternalServerError, "internal error")
		return
	}

	user := schemas.User{
		Name:           request.Name,
		Email:          request.Email,
		Password:       string(hash),
		Height:         request.Height,
		Weight:         request.Weight,
		Gender:         request.Gender,
		Goal:           request.Goal,
		DietType:       request.DietType,
		ActivityLevel:  request.ActivityLevel,
		Allergies:      request.Allergies,
		CaloriesTarget: request.CaloriesTarget,
		CaloriesBurned: request.CaloriesBurned,
		Country:        "Brasil",
		CreatedAt:      services.GetCurrentTime(),
	}

	if date, err := time.Parse(time.RFC3339, request.BirthDate); err == nil {
		user.BirthDate = date
	} else {
		logger.Errorf("error parsing birthDate: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, "error parsing birthDate")
		return
	}

	if err := db.Table(tables.User).Create(&user).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating on database")
		return
	}

	sendSuccess(ctx, user.ToResponse())
}

func DeleteUserHandler(ctx *gin.Context) {
	id := ctx.Query("id")

	if id == "" {
		sendError(ctx, http.StatusBadRequest, "id is required")
		return
	}

	user := schemas.User{}

	if err := db.Table(tables.User).First(&user, id).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "user not found")
		return
	}

	if err := db.Table(tables.User).Delete(&user).Error; err != nil {
		sendError(ctx, http.StatusInternalServerError, "error deleting")
		return
	}

	sendSuccess(ctx, user.ToResponse())
}

func UpdateUserHandler(ctx *gin.Context) {
	request := validators.UpdateUserRequest{}

	ctx.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if request.ID <= 0 {
		sendError(ctx, http.StatusBadRequest, "id is required")
		return
	}

	persistedUser := schemas.User{}

	if err := db.Table(tables.User).First(&persistedUser, request.ID).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "user not found")
		return
	}

	persistedUser.Name = request.Name
	persistedUser.Email = request.Email
	persistedUser.Height = request.Height
	persistedUser.Weight = request.Weight
	persistedUser.Allergies = request.Allergies
	persistedUser.Country = "Brasil"
	persistedUser.DietType = request.DietType
	persistedUser.Goal = request.Goal
	persistedUser.ActivityLevel = request.ActivityLevel
	persistedUser.CaloriesTarget = request.CaloriesTarget
	persistedUser.CaloriesBurned = request.CaloriesBurned

	// Only update password if provided and not empty
	if request.Password != "" {
		hash, cryptErr := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)

		if cryptErr != nil {
			logger.Errorf("error hashing password: %v", cryptErr.Error())
			sendError(ctx, http.StatusInternalServerError, "internal error")
			return
		}

		persistedUser.Password = string(hash)
	}

	if err := db.Table(tables.User).Save(&persistedUser).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating on database")
		return
	}

	sendSuccess(ctx, persistedUser.ToResponse())
}
