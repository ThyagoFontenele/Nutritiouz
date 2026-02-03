package handler

import (
	"net/http"
	"strconv"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
)

type AddFoodToMealRequest struct {
	MealType schemas.MealType `json:"mealType"`
	Day      string           `json:"day"` // formato: "2024-01-15"
	Food     schemas.FoodDTO  `json:"food"`
}

type ListMealsRequest struct {
	Day string `form:"day"` // formato: "2024-01-15"
}

func RemoveFoodFromMealHandler(ctx *gin.Context) {
	mealID := ctx.Query("mealId")
	foodID := ctx.Query("foodId")

	if mealID == "" {
		sendError(ctx, http.StatusBadRequest, "mealId is required")
		return
	}

	if foodID == "" {
		sendError(ctx, http.StatusBadRequest, "foodId is required")
		return
	}

	mealIDUint, err := strconv.ParseUint(mealID, 10, 32)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid mealId")
		return
	}

	authedUser := GetAuthedUser(ctx)

	// Verificar se a meal pertence ao usuário
	var userMeal schemas.UserDayMeal
	if err := db.Table(tables.UserDayMeal).Where("id = ? AND user_id = ?", mealIDUint, authedUser.ID).First(&userMeal).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "meal not found")
		return
	}

	var userMealFood schemas.MealFood
	if err := db.Table(tables.MealFood).Where("meal_id = ? AND food_id = ?", mealID, foodID).First(&userMealFood).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found in meal")
		return
	}

	if err := db.Table(tables.MealFood).Delete(&userMealFood).Error; err != nil {
		logger.Errorf("error removing food from meal: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error removing food")
		return
	}

	sendSuccess(ctx, userMealFood)
}

func ListMealsHandler(ctx *gin.Context) {
	var request ListMealsRequest
	if err := ctx.ShouldBindQuery(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid query parameters")
		return
	}

	authedUser := GetAuthedUser(ctx)

	// Parse da data
	var mealDay time.Time
	var err error
	if request.Day == "" {
		// Se não fornecido, usar data atual (UTC-3)
		mealDay = time.Now().UTC().Add(-3 * time.Hour)
	} else {
		mealDay, err = time.Parse("2006-01-02", request.Day)
		if err != nil {
			sendError(ctx, http.StatusBadRequest, "invalid day format, use YYYY-MM-DD")
			return
		}
	}

	// Buscar todas as meals do usuário para o dia especificado, ordenadas por tipo
	var userMeals []schemas.UserDayMeal
	if err := db.Table(tables.UserDayMeal).
		Where("user_id = ? AND day = ?", authedUser.ID, mealDay.Format("2006-01-02")).
		Order("type ASC").
		Find(&userMeals).Error; err != nil {
		logger.Errorf("error retrieving user meals: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error retrieving meals")
		return
	}

	// Para cada meal, buscar seus alimentos
	responses := make([]schemas.UserDayMealResponse, len(userMeals))
	for i, meal := range userMeals {
		responses[i] = schemas.UserDayMealResponse{
			ID:   meal.ID,
			Type: meal.Type,
			Day:  meal.Day,
		}

		var mealFoods []struct {
			MealID int
			schemas.FoodDTO
		}

		if err := db.Table(tables.MealFood+" meal_food").
			Select("meal_food.*, user_food.*").
			Joins("JOIN "+tables.UserFood+" user_food ON meal_food.food_id = user_food.id").
			Where("meal_food.meal_id = ?", meal.ID).
			Scan(&mealFoods).Error; err != nil {
			logger.Errorf("error retrieving meal foods: %v", err.Error())
			continue
		}

		foods := make([]schemas.FoodDTO, len(mealFoods))
		for j, mf := range mealFoods {
			foods[j] = schemas.FoodDTO{
				ID:       mf.ID,
				Name:     mf.Name,
				Weight:   mf.Weight,
				Calories: mf.Calories,
				Protein:  mf.Protein,
				Carbs:    mf.Carbs,
				Fats:     mf.Fats,
				Quantity: mf.Quantity,
				ByAI:     mf.ByAI,
			}
		}

		responses[i].Foods = foods
	}

	sendSuccess(ctx, responses)
}

func DeleteMealHandler(ctx *gin.Context) {
	mealID := ctx.Query("id")

	if mealID == "" {
		sendError(ctx, http.StatusBadRequest, "id is required")
		return
	}

	authedUser := GetAuthedUser(ctx)

	var userMeal schemas.UserDayMeal
	if err := db.Table(tables.UserDayMeal).Where("id = ? AND user_id = ?", mealID, authedUser.ID).First(&userMeal).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "meal not found")
		return
	}

	// Deletar todos os alimentos associados à refeição
	if err := db.Table(tables.MealFood).Where("meal_id = ?", mealID).Delete(&schemas.MealFood{}).Error; err != nil {
		logger.Errorf("error deleting meal foods: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error deleting meal foods")
		return
	}

	// Deletar a refeição
	if err := db.Table(tables.UserDayMeal).Delete(&userMeal).Error; err != nil {
		logger.Errorf("error deleting meal: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error deleting meal")
		return
	}

	sendSuccess(ctx, userMeal)
}

func AddFoodToMealHandler(ctx *gin.Context) {
	request := AddFoodToMealRequest{}

	if err := ctx.BindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if request.MealType < 1 || request.MealType > 4 {
		sendError(ctx, http.StatusBadRequest, "invalid meal type")
		return
	}

	if request.Food.Quantity <= 0 {
		sendError(ctx, http.StatusBadRequest, "quantity must be greater than 0")
		return
	}

	authedUser := GetAuthedUser(ctx)

	// Parse da data
	var mealDay time.Time
	var err error
	if request.Day == "" {
		// Se não fornecido, usar data atual (UTC-3)
		mealDay = time.Now().UTC().Add(-3 * time.Hour)
	} else {
		mealDay, err = time.Parse("2006-01-02", request.Day)
		if err != nil {
			sendError(ctx, http.StatusBadRequest, "invalid day format, use YYYY-MM-DD")
			return
		}
	}

	mealDay = time.Date(mealDay.Year(), mealDay.Month(), mealDay.Day(), 0, 0, 0, 0, time.UTC)

	// Buscar ou criar a meal
	var userMeal schemas.UserDayMeal
	err = db.Table(tables.UserDayMeal).
		Where("user_id = ? AND day = ? AND type = ?", authedUser.ID, mealDay.Format("2006-01-02"), request.MealType).
		First(&userMeal).Error

	if err != nil {
		// Meal não existe, criar uma nova
		userMeal = schemas.UserDayMeal{
			Type:   request.MealType,
			UserID: authedUser.ID,
			Day:    mealDay,
		}

		if err := db.Table(tables.UserDayMeal).Create(&userMeal).Error; err != nil {
			logger.Errorf("error creating user meal: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error creating meal")
			return
		}
	}

	var foodID uint
	var food schemas.UserFood
	// Se FoodID não foi fornecido, criar nova food
	if request.Food.ID == 0 {
		if request.Food.Name == "" {
			sendError(ctx, http.StatusBadRequest, "name is required when creating new food")
			return
		}

		food = schemas.UserFood{
			Name:      request.Food.Name,
			Weight:    request.Food.Weight,
			Calories:  request.Food.Calories,
			Protein:   request.Food.Protein,
			Carbs:     request.Food.Carbs,
			Fats:      request.Food.Fats,
			ByAI:      false,
			CreatedBy: authedUser.ID,
			CreatedAt: time.Now().UTC(),
		}

		if err := db.Table(tables.UserFood).Create(&food).Error; err != nil {
			logger.Errorf("error creating food: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error creating food")
			return
		}

		foodID = food.ID
	} else {
		// Verificar se o food existe
		if err := db.Table(tables.UserFood).First(&food, request.Food.ID).Error; err != nil {
			sendError(ctx, http.StatusNotFound, "food not found")
			return
		}

		foodID = request.Food.ID

		var existingMealFood schemas.MealFood
		err = db.Table(tables.MealFood).
			Where("meal_id = ? AND food_id = ?", userMeal.ID, foodID).
			First(&existingMealFood).Error

		if err == nil {
			// Atualizar quantidade se já existe
			existingMealFood.Quantity += request.Food.Quantity
			if err := db.Table(tables.MealFood).Save(&existingMealFood).Error; err != nil {
				logger.Errorf("error updating food quantity: %v", err.Error())
				sendError(ctx, http.StatusInternalServerError, "error updating food quantity")
				return
			}

			sendSuccess(ctx, existingMealFood)
			return
		}
	}

	userMealFood := schemas.MealFood{
		MealID:   userMeal.ID,
		FoodID:   foodID,
		Quantity: request.Food.Quantity,
	}

	if err := db.Table(tables.MealFood).Create(&userMealFood).Error; err != nil {
		logger.Errorf("error adding food to meal: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error adding food to meal")
		return
	}

	request.Food = food.ToResponse(request.Food.Quantity)
	sendSuccess(ctx, request)
}
