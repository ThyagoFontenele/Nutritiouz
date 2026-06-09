package handler

import (
	"net/http"
	"strconv"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
)

type AddFoodToMealRequest struct {
	MealType schemas.MealType `json:"mealType"`
	MealId   uint             `json:"mealId"` // opcional, usado para atualizar uma meal existente
	Day      string           `json:"day"`    // formato: 2024-01-15
	Food     schemas.FoodDTO  `json:"food"`
}

type ListMealsRequest struct {
	Day string `form:"day"` // format: 2024-01-15
}

type ListMealRangeRequest struct {
	From string `form:"from"` // format: 2024-01-15
	To   string `form:"to"`   // format: 2024-01-15
}

type DayTotalsResponse struct {
	Day      string `json:"day"`
	Calories int    `json:"calories"`
	Protein  int    `json:"protein"`
	Carbs    int    `json:"carbs"`
	Fats     int    `json:"fats"`
}

const mealRangeMaxDays = 366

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

	if err := db.Table(tables.MealFood).Where("meal_id = ? AND food_id = ?", mealID, foodID).Delete(&userMealFood).Error; err != nil {
		logger.Errorf("error removing food from meal: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error removing food")
		return
	}

	// Verificar se o food está em outras refeições
	var count int64
	if err := db.Table(tables.MealFood).Where("food_id = ?", foodID).Count(&count).Error; err != nil {
		logger.Errorf("error counting food usage: %v", err.Error())
	} else if count == 0 {
		// Se não está em nenhuma outra refeição, deletar o food
		if err := db.Table(tables.UserFood).Where("id = ?", foodID).Delete(&schemas.UserFood{}).Error; err != nil {
			logger.Errorf("error deleting unused food: %v", err.Error())
		}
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
	now := services.GetCurrentTime().Add(-3 * time.Hour)

	var mealDay time.Time
	var err error
	if request.Day == "" {
		// Se não fornecido, usar data atual (UTC-3)
		mealDay = now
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
			}
		}

		responses[i].Foods = foods
	}

	sendSuccess(ctx, responses)
}

func ListMealRangeHandler(ctx *gin.Context) {
	var request ListMealRangeRequest
	if err := ctx.ShouldBindQuery(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid query parameters")
		return
	}

	if request.From == "" || request.To == "" {
		sendError(ctx, http.StatusBadRequest, "from and to are required")
		return
	}

	from, err := time.Parse("2006-01-02", request.From)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid from format, use YYYY-MM-DD")
		return
	}

	to, err := time.Parse("2006-01-02", request.To)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid to format, use YYYY-MM-DD")
		return
	}

	if to.Before(from) {
		sendError(ctx, http.StatusBadRequest, "to must be on or after from")
		return
	}

	if int(to.Sub(from).Hours()/24) >= mealRangeMaxDays {
		sendError(ctx, http.StatusBadRequest, "range too large")
		return
	}

	authedUser := GetAuthedUser(ctx)

	type rangeRow struct {
		Day      time.Time
		Calories int
		Protein  int
		Carbs    int
		Fats     int
	}

	var rows []rangeRow
	query := `
		SELECT
			udm.day                            AS day,
			COALESCE(SUM(uf.calories * mf.quantity), 0) AS calories,
			COALESCE(SUM(uf.protein  * mf.quantity), 0) AS protein,
			COALESCE(SUM(uf.carbs    * mf.quantity), 0) AS carbs,
			COALESCE(SUM(uf.fats     * mf.quantity), 0) AS fats
		FROM ` + tables.UserDayMeal + ` udm
		LEFT JOIN ` + tables.MealFood + ` mf ON mf.meal_id = udm.id
		LEFT JOIN ` + tables.UserFood + ` uf ON uf.id      = mf.food_id
		WHERE udm.user_id = ? AND udm.day BETWEEN ? AND ?
		GROUP BY udm.day
		ORDER BY udm.day ASC`

	if err := db.Raw(query, authedUser.ID, from.Format("2006-01-02"), to.Format("2006-01-02")).Scan(&rows).Error; err != nil {
		logger.Errorf("error retrieving meal range: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error retrieving meal range")
		return
	}

	responses := make([]DayTotalsResponse, len(rows))
	for i, row := range rows {
		responses[i] = DayTotalsResponse{
			Day:      row.Day.Format("2006-01-02"),
			Calories: row.Calories,
			Protein:  row.Protein,
			Carbs:    row.Carbs,
			Fats:     row.Fats,
		}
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

func SaveMealFoodHandler(ctx *gin.Context) {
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
		mealDay = services.GetCurrentTime().Add(-3 * time.Hour)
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

	var food schemas.UserFood
	// Se FoodID não foi fornecido, criar nova food
	if request.Food.ID == 0 {
		createNewFood(ctx, userMeal, request, authedUser.ID)
		return
	}

	// Verificar se o food existe
	if err := db.Table(tables.UserFood).First(&food, request.Food.ID).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found")
		return
	}

	foodChanged := food.Name != request.Food.Name ||
		food.Weight != request.Food.Weight ||
		food.Calories != request.Food.Calories ||
		food.Protein != request.Food.Protein ||
		food.Carbs != request.Food.Carbs ||
		food.Fats != request.Food.Fats

	if foodChanged {
		// Contar quantas vezes este food está sendo usado em meal_food
		var usageCount int64
		if err := db.Table(tables.MealFood).Where("food_id = ?", request.Food.ID).Count(&usageCount).Error; err != nil {
			logger.Errorf("error counting food usage: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error counting food usage")
			return
		}

		if usageCount > 1 {
			createNewFood(ctx, userMeal, request, authedUser.ID)
			return
		}

		// Está em apenas um meal_food, atualizar o UserFood existente
		food.Name = request.Food.Name
		food.Weight = request.Food.Weight
		food.Calories = request.Food.Calories
		food.Protein = request.Food.Protein
		food.Carbs = request.Food.Carbs
		food.Fats = request.Food.Fats

		if err := db.Table(tables.UserFood).Save(&food).Error; err != nil {
			logger.Errorf("error updating food: %v", err.Error())
			sendError(ctx, http.StatusInternalServerError, "error updating food")
			return
		}
	} else {
		// Verifica se o food já existe na meal
		var mealFood schemas.MealFood
		err := db.Table(tables.MealFood).Where("meal_id = ? AND food_id = ?", userMeal.ID, food.ID).First(&mealFood).Error
		if err == nil {
			// Já existe, aumenta a quantidade
			mealFood.Quantity = request.Food.Quantity
			if err := db.Table(tables.MealFood).Where("meal_id = ? AND food_id = ?", userMeal.ID, food.ID).Save(&mealFood).Error; err != nil {
				logger.Errorf("error updating meal food quantity: %v", err.Error())
				sendError(ctx, http.StatusInternalServerError, "error updating meal food quantity")
				return
			}
			request.Food = food.ToResponse(mealFood.Quantity)
			request.MealId = mealFood.MealID
			sendSuccess(ctx, request)
			return
		} else {
			// Não existe, adiciona novo mealFood
			mealFood = schemas.MealFood{
				MealID:   userMeal.ID,
				FoodID:   food.ID,
				Quantity: request.Food.Quantity,
			}
			if err := db.Table(tables.MealFood).Create(&mealFood).Error; err != nil {
				logger.Errorf("error adding food to meal: %v", err.Error())
				sendError(ctx, http.StatusInternalServerError, "error adding food to meal")
				return
			}
			request.Food = food.ToResponse(mealFood.Quantity)
			request.MealId = mealFood.MealID
			sendSuccess(ctx, request)
			return
		}
	}

	// fallback (não deveria chegar aqui)
	request.Food = food.ToResponse(request.Food.Quantity)
	sendSuccess(ctx, request)
}

func SearchUserFoodHandler(ctx *gin.Context) {
	query := ctx.Query("q")
	if len(query) < 3 {
		sendError(ctx, http.StatusBadRequest, "query must be at least 3 characters")
		return
	}

	authedUser := GetAuthedUser(ctx)

	// Own foods: deduplicated by name (most recent entry per name)
	var ownFoods []schemas.UserFood
	db.Table(tables.UserFood).
		Where("created_by = ? AND name LIKE ?", authedUser.ID, "%"+query+"%").
		Limit(5).
		Find(&ownFoods)

	// Nutritionist foods linked to this patient via bridge table
	var nutriFoods []schemas.UserFood
	db.Table(tables.UserFood+" uf").
		Select("uf.*").
		Joins("INNER JOIN "+tables.NutritionistPatientFood+" npf ON npf.food_id = uf.id").
		Where("npf.patient_id = ? AND uf.name LIKE ?", authedUser.ID, "%"+query+"%").
		Order("uf.created_at DESC").
		Limit(5).
		Find(&nutriFoods)

	nutriFoodIDSet := make(map[uint]bool)
	for _, f := range nutriFoods {
		nutriFoodIDSet[f.ID] = true
	}

	// Merge: own foods first, then nutri foods not already included, capped at 5
	merged := make([]schemas.FoodDTO, 0, 5)
	seen := make(map[uint]bool)

	for _, f := range ownFoods {
		if len(merged) >= 5 {
			break
		}
		dto := f.ToResponse(1)
		dto.ByNutritionist = nutriFoodIDSet[f.ID]
		merged = append(merged, dto)
		seen[f.ID] = true
	}

	for _, f := range nutriFoods {
		if len(merged) >= 5 {
			break
		}
		if seen[f.ID] {
			continue
		}
		dto := f.ToResponse(1)
		dto.ByNutritionist = true
		merged = append(merged, dto)
	}

	sendSuccess(ctx, merged)
}

func createNewFood(ctx *gin.Context, userMeal schemas.UserDayMeal, request AddFoodToMealRequest, userId uint) {
	var duplicateFoodCount int64

	if err := db.Table(tables.UserFood).
		Where("created_by = ? AND LOWER(name) = LOWER(?) AND weight = ?", userId, request.Food.Name, request.Food.Weight).
		Count(&duplicateFoodCount).Error; err != nil {
		logger.Errorf("error checking food usage: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error checking food usage")
		return
	}

	if duplicateFoodCount > 0 {
		sendError(ctx, http.StatusConflict, "Você já tem um alimento com este nome e peso")
		return
	}

	newFood := schemas.UserFood{
		Name:      request.Food.Name,
		Weight:    request.Food.Weight,
		Calories:  request.Food.Calories,
		Protein:   request.Food.Protein,
		Carbs:     request.Food.Carbs,
		Fats:      request.Food.Fats,
		CreatedBy: userId,
		CreatedAt: services.GetCurrentTime(),
	}

	if err := db.Table(tables.UserFood).Create(&newFood).Error; err != nil {
		logger.Errorf("error creating new food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating new food")
		return
	}

	userMealFood := schemas.MealFood{
		MealID:   userMeal.ID,
		FoodID:   newFood.ID,
		Quantity: request.Food.Quantity,
	}

	if err := db.Table(tables.MealFood).Create(&userMealFood).Error; err != nil {
		logger.Errorf("error adding food to meal: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error adding food to meal")
		return
	}

	request.MealId = userMealFood.MealID
	request.Food = newFood.ToResponse(request.Food.Quantity)
	sendSuccess(ctx, request)
}
