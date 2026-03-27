package handler

import (
	"net/http"
	"strconv"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
)

func GetPatientHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || patientID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid patient id")
		return
	}

	// Verify the patient belongs to this nutritionist
	var np schemas.NutritionistPatient
	if err := db.Table(tables.NutritionistPatient).
		Where("nutritionist_id = ? AND user_id = ?", nutritionist.ID, patientID).
		First(&np).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var patient schemas.UserResponse
	if err := db.Table(tables.User).
		Select("id, name, email, height, weight, gender, diet_type, activity_level, goal, calories_target, allergies, country, birth_date, created_at").
		Where("id = ?", patientID).
		First(&patient).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	sendSuccess(ctx, patient)
}

func ListPatientFoodsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || patientID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid patient id")
		return
	}

	// Verify the patient belongs to this nutritionist
	var np schemas.NutritionistPatient
	if err := db.Table(tables.NutritionistPatient).
		Where("nutritionist_id = ? AND user_id = ?", nutritionist.ID, patientID).
		First(&np).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var foods []schemas.FoodDTO
	if err := db.Table(tables.NutritionistPatientFood+" npf").
		Select("uf.id, uf.name, uf.weight, uf.calories, uf.protein, uf.carbs, uf.fats, uf.by_ai").
		Joins("JOIN "+tables.UserFood+" uf ON uf.id = npf.food_id").
		Where("npf.nutritionist_id = ? AND npf.patient_id = ?", nutritionist.ID, patientID).
		Order("npf.created_at DESC").
		Scan(&foods).Error; err != nil {
		logger.Errorf("error listing patient foods: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing foods")
		return
	}

	for i := range foods {
		foods[i].Quantity = 1
	}

	sendSuccess(ctx, foods)
}

func CreatePatientFoodHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || patientID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid patient id")
		return
	}

	// Verify the patient belongs to this nutritionist
	var np schemas.NutritionistPatient
	if err := db.Table(tables.NutritionistPatient).
		Where("nutritionist_id = ? AND user_id = ?", nutritionist.ID, patientID).
		First(&np).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var request schemas.FoodDTO
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if request.Name == "" {
		sendError(ctx, http.StatusBadRequest, "name is required")
		return
	}
	if request.Weight <= 0 {
		sendError(ctx, http.StatusBadRequest, "weight must be greater than 0")
		return
	}

	now := services.GetCurrentTime()

	food := schemas.UserFood{
		Name:      request.Name,
		Weight:    request.Weight,
		Calories:  request.Calories,
		Protein:   request.Protein,
		Carbs:     request.Carbs,
		Fats:      request.Fats,
		CreatedBy: nutritionist.ID,
		CreatedAt: now,
	}

	if err := db.Table(tables.UserFood).Create(&food).Error; err != nil {
		logger.Errorf("error creating food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error creating food")
		return
	}

	npf := schemas.NutritionistPatientFood{
		NutritionistID: nutritionist.ID,
		PatientID:      uint(patientID),
		FoodID:         food.ID,
		CreatedAt:      now,
	}

	if err := db.Table(tables.NutritionistPatientFood).Create(&npf).Error; err != nil {
		logger.Errorf("error creating nutritionist patient food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error linking food to patient")
		return
	}

	result := food.ToResponse(1)
	result.ByNutritionist = true
	sendSuccess(ctx, result)
}

func UpdatePatientFoodHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || patientID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid patient id")
		return
	}

	foodID, err := strconv.ParseUint(ctx.Param("foodId"), 10, 32)
	if err != nil || foodID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid food id")
		return
	}

	// Verify ownership via bridge table
	var npf schemas.NutritionistPatientFood
	if err := db.Table(tables.NutritionistPatientFood).
		Where("nutritionist_id = ? AND patient_id = ? AND food_id = ?", nutritionist.ID, patientID, foodID).
		First(&npf).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found")
		return
	}

	var request schemas.FoodDTO
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	if request.Name == "" {
		sendError(ctx, http.StatusBadRequest, "name is required")
		return
	}
	if request.Weight <= 0 {
		sendError(ctx, http.StatusBadRequest, "weight must be greater than 0")
		return
	}

	var food schemas.UserFood
	if err := db.Table(tables.UserFood).First(&food, foodID).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found")
		return
	}

	food.Name = request.Name
	food.Weight = request.Weight
	food.Calories = request.Calories
	food.Protein = request.Protein
	food.Carbs = request.Carbs
	food.Fats = request.Fats

	if err := db.Table(tables.UserFood).Save(&food).Error; err != nil {
		logger.Errorf("error updating food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error updating food")
		return
	}

	result := food.ToResponse(1)
	result.ByNutritionist = true
	sendSuccess(ctx, result)
}

func DeletePatientFoodHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, err := strconv.ParseUint(ctx.Param("id"), 10, 32)
	if err != nil || patientID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid patient id")
		return
	}

	foodID, err := strconv.ParseUint(ctx.Param("foodId"), 10, 32)
	if err != nil || foodID == 0 {
		sendError(ctx, http.StatusBadRequest, "invalid food id")
		return
	}

	// Verify ownership via bridge table
	var npf schemas.NutritionistPatientFood
	if err := db.Table(tables.NutritionistPatientFood).
		Where("nutritionist_id = ? AND patient_id = ? AND food_id = ?", nutritionist.ID, patientID, foodID).
		First(&npf).Error; err != nil {
		sendError(ctx, http.StatusNotFound, "food not found")
		return
	}

	// Delete bridge row
	if err := db.Table(tables.NutritionistPatientFood).Delete(&npf).Error; err != nil {
		logger.Errorf("error deleting nutritionist patient food: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error deleting food link")
		return
	}

	// Delete UserFood only if no other patient relationship exists and not used in any MealFood
	var patientFoodCount int64
	db.Table(tables.NutritionistPatientFood).Where("food_id = ?", foodID).Count(&patientFoodCount)

	var mealFoodCount int64
	db.Table(tables.MealFood).Where("food_id = ?", foodID).Count(&mealFoodCount)

	if patientFoodCount == 0 && mealFoodCount == 0 {
		if err := db.Table(tables.UserFood).Where("id = ?", foodID).Delete(&schemas.UserFood{}).Error; err != nil {
			logger.Errorf("error deleting unused food: %v", err.Error())
		}
	}

	sendSuccess(ctx, gin.H{"message": "food deleted"})
}

func SearchNutritionistFoodsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	query := ctx.Query("q")
	if len(query) < 3 {
		sendError(ctx, http.StatusBadRequest, "query must be at least 3 characters")
		return
	}

	var foods []schemas.UserFood
	if err := db.Table(tables.NutritionistPatientFood+" npf").
		Select("uf.*").
		Joins("JOIN "+tables.UserFood+" uf ON uf.id = npf.food_id").
		Where("npf.nutritionist_id = ? AND uf.name LIKE ?", nutritionist.ID, "%"+query+"%").
		Group("uf.name").
		Order("uf.created_at DESC").
		Limit(5).
		Find(&foods).Error; err != nil {
		logger.Errorf("error searching nutritionist foods: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error searching foods")
		return
	}

	results := make([]schemas.FoodDTO, len(foods))
	for i, f := range foods {
		results[i] = f.ToResponse(1)
	}

	sendSuccess(ctx, results)
}
