package handler

import (
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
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
		Description:    request.Description,
		Allergies:      request.Allergies,
		Preferences:    request.Preferences,
		CaloriesTarget: request.CaloriesTarget,
		Country:        "Brasil",
		CreatedAt:      time.Now().UTC(),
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
	request := validators.SaveUserRequest{}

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

	user := schemas.User{
		ID:             request.ID,
		Name:           request.Name,
		Email:          request.Email,
		Password:       request.Password,
		Preferences:    request.Preferences,
		Allergies:      request.Allergies,
		Goal:           request.Goal,
		DietType:       request.DietType,
		Country:        "Brasil",
		Height:         request.Height,
		Weight:         request.Weight,
		ActivityLevel:  request.ActivityLevel,
		CaloriesTarget: request.CaloriesTarget,
	}

	persistedUser := schemas.User{}

	if err := db.Table(tables.User).First(&persistedUser, user.ID).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "user not found")
		return
	}

	persistedUser.Name = user.Name
	persistedUser.Email = user.Email
	persistedUser.Password = user.Password
	persistedUser.Height = user.Height
	persistedUser.Weight = user.Weight
	persistedUser.Preferences = user.Preferences
	persistedUser.Allergies = user.Allergies
	persistedUser.Country = user.Country
	persistedUser.DietType = user.DietType
	persistedUser.Goal = user.Goal
	persistedUser.ActivityLevel = user.ActivityLevel
	persistedUser.CaloriesTarget = user.CaloriesTarget

	if err := db.Table(tables.User).Save(&persistedUser).Error; err != nil {
		logger.Errorf("error creating: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating on database")
		return
	}

	sendSuccess(ctx, persistedUser.ToResponse())
}
