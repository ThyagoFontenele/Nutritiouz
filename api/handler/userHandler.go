package handler

import (
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Healthy/db"
	"github.com/ThyagoFontenele/Healthy/schemas"
	"github.com/ThyagoFontenele/Healthy/validators"
	"github.com/gin-gonic/gin"
)

func CreateUserHandler(ctx *gin.Context) {
	request := validators.SaveUserRequest{}

	ctx.BindJSON(&request)

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	user := schemas.User{
		Name:      request.Name,
		Email:     request.Email,
		Password:  request.Password,
		Height:    request.Height,
		Weight:    request.Weight,
		CreatedAt: time.Now().UTC(),
	}

	if err := db.Table(tables.User).Create(&user).Error; err != nil {
		logger.Errorf("error creating user: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating user on database")
		return
	}

	sendSuccess(ctx, "create-user", user.ToResponse())
}

func ShowUserHandler(ctx *gin.Context) {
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

	sendSuccess(ctx, "show-user", user.ToResponse())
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
		sendError(ctx, http.StatusInternalServerError, "error deleting user")
		return
	}

	sendSuccess(ctx, "delete-user", user.ToResponse())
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
		ID:       request.ID,
		Name:     request.Name,
		Email:    request.Email,
		Password: request.Password,
		Height:   request.Height,
		Weight:   request.Weight,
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

	if err := db.Table(tables.User).Save(&persistedUser).Error; err != nil {
		logger.Errorf("error creating user: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating user on database")
		return
	}

	sendSuccess(ctx, "update-user", persistedUser.ToResponse())
}

func ListUsersHandler(ctx *gin.Context) {
	users := []schemas.UserResponse{}

	if err := db.Table(tables.User).Find(&users).Error; err != nil {
		sendError(ctx, http.StatusInternalServerError, "erro listing users")
		return
	}

	sendSuccess(ctx, "list-users", users)
}
