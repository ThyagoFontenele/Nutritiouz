package handler

import (
	"errors"
	"net/http"
	"strconv"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/ThyagoFontenele/Nutritiouz/services"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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
		Select("id, name, email, height, weight, gender, diet_type, activity_level, goal, calories_burned, allergies, country, birth_date, created_at").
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

	var foods = make([]schemas.FoodDTO, 0)
	if err := db.Table(tables.NutritionistPatientFood+" npf").
		Select("uf.id, uf.name, uf.weight, uf.calories, uf.protein, uf.carbs, uf.fats").
		Joins("JOIN "+tables.UserFood+" uf ON uf.id = npf.food_id").
		Where("npf.nutritionist_id = ? AND npf.patient_id = ?", nutritionist.ID, patientID).
		Order("npf.created_at DESC").
		Scan(&foods).Error; err != nil {
		logger.Errorf("error listing patient foods: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing foods")
		return
	}

	if err := attachMealTypes(foods); err != nil {
		logger.Errorf("error loading meal types: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing foods")
		return
	}

	if err := attachSubstituteIDs(uint(patientID), foods); err != nil {
		logger.Errorf("error loading food substitutes: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error listing foods")
		return
	}

	sendSuccess(ctx, foods)
}

// sanitizeMealTypes valida (1..4) e deduplica as tags de refeição enviadas pelo
// nutricionista. Retorna ok=false se algum valor estiver fora do intervalo. A
// fatia devolvida nunca é nil (serializa como [] quando vazia).
func sanitizeMealTypes(in []schemas.MealType) ([]schemas.MealType, bool) {
	seen := make(map[schemas.MealType]bool, len(in))
	out := make([]schemas.MealType, 0, len(in))
	for _, mt := range in {
		if mt < schemas.MealTypeBreakfast || mt > schemas.MealTypeDinner {
			return nil, false
		}
		if seen[mt] {
			continue
		}
		seen[mt] = true
		out = append(out, mt)
	}
	return out, true
}

// validatePrescribedMealTypes valida as refeições de um alimento prescrito: é
// obrigatório marcar ao menos uma, porque é a refeição que põe o alimento num
// card da aba Refeições. Só o nutricionista passa por aqui; os alimentos que o
// paciente registra seguem sem tag.
func validatePrescribedMealTypes(in []schemas.MealType) ([]schemas.MealType, error) {
	mealTypes, ok := sanitizeMealTypes(in)
	if !ok {
		return nil, errors.New("invalid meal type")
	}
	if len(mealTypes) == 0 {
		return nil, errors.New("at least one meal type is required")
	}
	return mealTypes, nil
}

// replaceFoodMealTypes substitui o conjunto de tags de um alimento pelas fornecidas
// (apaga as antigas e insere as novas). Usado tanto na criação quanto na edição.
func replaceFoodMealTypes(foodID uint, mealTypes []schemas.MealType) error {
	if err := db.Table(tables.FoodMealType).
		Where("food_id = ?", foodID).
		Delete(&schemas.FoodMealType{}).Error; err != nil {
		return err
	}

	if len(mealTypes) == 0 {
		return nil
	}

	rows := make([]schemas.FoodMealType, len(mealTypes))
	for i, mt := range mealTypes {
		rows[i] = schemas.FoodMealType{FoodID: foodID, MealType: mt}
	}

	return db.Table(tables.FoodMealType).Create(&rows).Error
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

	mealTypes, err := validatePrescribedMealTypes(request.MealTypes)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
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

	if err := replaceFoodMealTypes(food.ID, mealTypes); err != nil {
		logger.Errorf("error saving food meal types: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error saving meal types")
		return
	}

	result := food.ToResponse(1)
	result.ByNutritionist = true
	result.MealTypes = mealTypes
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

	mealTypes, err := validatePrescribedMealTypes(request.MealTypes)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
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

	if err := replaceFoodMealTypes(food.ID, mealTypes); err != nil {
		logger.Errorf("error updating food meal types: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error updating meal types")
		return
	}

	result := food.ToResponse(1)
	result.ByNutritionist = true
	result.MealTypes = mealTypes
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

	// A ponte e as substituições saem juntas: o UserFood pode ficar (está em
	// refeições), mas um alimento fora da prescrição não substitui nenhum outro.
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Table(tables.NutritionistPatientFood).Delete(&npf).Error; err != nil {
			return err
		}
		return deleteFoodSubstitutions(tx, uint(patientID), uint(foodID))
	}); err != nil {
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
