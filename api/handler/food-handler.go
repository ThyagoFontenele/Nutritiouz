package handler

import (
	"net/http"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/validators"
	"github.com/gin-gonic/gin"
)

func CreateUserFoodHandler(ctx *gin.Context) {
	request := validators.SaveUserFoodRequest{}

	if err := ctx.BindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	authedUser := GetAuthedUser(ctx)

	userFood := schemas.UserFood{
		Name:      request.Name,
		Weight:    request.Weight,
		Calories:  request.Calories,
		Protein:   request.Protein,
		Carbs:     request.Carbs,
		Fats:      request.Fats,
		Sort:      request.Sort,
		UserID:    authedUser.ID,
		CreatedAt: time.Now().UTC(),
	}

	if err := db.Table(tables.UserFood).Create(&userFood).Error; err != nil {
		logger.Errorf("error creating user food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating on database")
		return
	}

	sendSuccess(ctx, "create-user-food", userFood.ToResponse())
}

func ListUserFoodHandler(ctx *gin.Context) {
	authedUser := GetAuthedUser(ctx)

	var userFoods []schemas.UserFood

	if err := db.Table(tables.UserFood).Where("user_id = ?", authedUser.ID).Order("sort ASC").Find(&userFoods).Error; err != nil {
		logger.Errorf("error listing user foods: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error retrieving foods")
		return
	}

	responses := []schemas.UserFoodResponse{}

	for _, food := range userFoods {
		responses = append(responses, food.ToResponse())
	}

	sendSuccess(ctx, "list-user-foods", responses)
}

func ShowUserFoodHandler(ctx *gin.Context) {
	id := ctx.Query("id")

	if id == "" {
		sendError(ctx, http.StatusBadRequest, "id is required")
		return
	}

	var userFood schemas.UserFood

	if err := db.Table(tables.UserFood).First(&userFood, id).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found")
		return
	}

	authedUser := GetAuthedUser(ctx)
	if authedUser.ID != userFood.UserID {
		sendError(ctx, http.StatusForbidden, "forbidden")
		return
	}

	sendSuccess(ctx, "show-user-food", userFood.ToResponse())
}

func UpdateUserFoodHandler(ctx *gin.Context) {
	request := validators.SaveUserFoodRequest{}

	if err := ctx.BindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := request.Validate(); err != nil {
		logger.Errorf("validation error: %v", err.Error())
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if request.ID <= 0 {
		sendError(ctx, http.StatusBadRequest, "id is required")
		return
	}

	var persistedFood schemas.UserFood

	if err := db.Table(tables.UserFood).First(&persistedFood, request.ID).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found")
		return
	}

	authedUser := GetAuthedUser(ctx)
	if authedUser.ID != persistedFood.UserID {
		sendError(ctx, http.StatusForbidden, "forbidden")
		return
	}

	persistedFood.Name = request.Name
	persistedFood.Weight = request.Weight
	persistedFood.Calories = request.Calories
	persistedFood.Protein = request.Protein
	persistedFood.Carbs = request.Carbs
	persistedFood.Fats = request.Fats
	persistedFood.Sort = request.Sort

	if err := db.Table(tables.UserFood).Save(&persistedFood).Error; err != nil {
		logger.Errorf("error updating user food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error updating on database")
		return
	}

	sendSuccess(ctx, "update-user-food", persistedFood.ToResponse())
}

func DeleteUserFoodHandler(ctx *gin.Context) {
	id := ctx.Query("id")

	if id == "" {
		sendError(ctx, http.StatusBadRequest, "id is required")
		return
	}

	var userFood schemas.UserFood

	if err := db.Table(tables.UserFood).First(&userFood, id).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found")
		return
	}

	authedUser := GetAuthedUser(ctx)
	if authedUser.ID != userFood.UserID {
		sendError(ctx, http.StatusForbidden, "forbidden")
		return
	}

	if err := db.Table(tables.UserFood).Delete(&userFood).Error; err != nil {
		logger.Errorf("error deleting user food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error deleting")
		return
	}

	sendSuccess(ctx, "delete-user-food", userFood.ToResponse())
}
