package handler

import (
	"fmt"
	"net/http"
	"sort"
	"time"

	tables "github.com/ThyagoFontenele/Nutritiouz/db"
	"github.com/ThyagoFontenele/Nutritiouz/schemas"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Intervalos aceitos para os limites. Servem para barrar erro de digitação (um
// zero a mais), não para impor uma conduta nutricional.
const (
	maxCaloriesGoal = 10000
	maxMacroGoal    = 1000
)

// validateNutritionGoals confere o que o nutricionista enviou: cada macro é nulo
// ou positivo dentro do intervalo, e cada refeição aparece no máximo uma vez.
// Devolve as refeições ordenadas por tipo, nunca nil, e o limite do dia já
// calculado a partir delas (o dailyCalories recebido é ignorado).
func validateNutritionGoals(in schemas.NutritionGoalsDTO) (schemas.NutritionGoalsDTO, error) {
	macros := []struct {
		name  string
		value *int
	}{
		{"protein", in.Protein},
		{"carbs", in.Carbs},
		{"fats", in.Fats},
	}
	for _, field := range macros {
		if field.value != nil && (*field.value <= 0 || *field.value > maxMacroGoal) {
			return in, fmt.Errorf("%s must be between 1 and %d", field.name, maxMacroGoal)
		}
	}

	seen := make(map[schemas.MealType]bool, len(in.Meals))
	meals := make([]schemas.MealCalorieGoalDTO, 0, len(in.Meals))
	for _, meal := range in.Meals {
		if meal.MealType < schemas.MealTypeBreakfast || meal.MealType > schemas.MealTypeDinner {
			return in, fmt.Errorf("invalid meal type %d", meal.MealType)
		}
		if seen[meal.MealType] {
			return in, fmt.Errorf("duplicated meal type %d", meal.MealType)
		}
		if meal.Calories <= 0 || meal.Calories > maxCaloriesGoal {
			return in, fmt.Errorf("meal calories must be between 1 and %d", maxCaloriesGoal)
		}
		seen[meal.MealType] = true
		meals = append(meals, meal)
	}
	sort.Slice(meals, func(i, j int) bool { return meals[i].MealType < meals[j].MealType })

	in.Meals = meals
	in.DailyCalories = dailyCaloriesFromMeals(meals)
	return in, nil
}

// dailyCaloriesFromMeals soma os limites das refeições. Só vira limite do dia
// quando as quatro refeições têm limite; com alguma faltando devolve nil e o
// paciente segue com a própria estimativa. Espera refeições já validadas (tipos
// válidos sem repetição), então MealTypeCount itens são todas as refeições.
func dailyCaloriesFromMeals(meals []schemas.MealCalorieGoalDTO) *int {
	if len(meals) < schemas.MealTypeCount {
		return nil
	}

	total := 0
	for _, meal := range meals {
		total += meal.Calories
	}
	return &total
}

// loadNutritionGoals lê os limites do paciente. Sem linha gravada, devolve tudo
// nulo e nenhuma refeição: é o mesmo que "nada definido".
func loadNutritionGoals(patientID uint) (schemas.NutritionGoalsDTO, error) {
	goals := schemas.NutritionGoalsDTO{Meals: make([]schemas.MealCalorieGoalDTO, 0)}

	var rows []schemas.PatientNutritionGoal
	if err := db.Table(tables.PatientNutritionGoal).
		Where("patient_id = ?", patientID).
		Limit(1).
		Find(&rows).Error; err != nil {
		return goals, err
	}
	if len(rows) > 0 {
		goals.Protein = rows[0].Protein
		goals.Carbs = rows[0].Carbs
		goals.Fats = rows[0].Fats
	}

	if err := db.Table(tables.PatientMealCalorieGoal).
		Select("meal_type, calories").
		Where("patient_id = ?", patientID).
		Order("meal_type").
		Scan(&goals.Meals).Error; err != nil {
		return goals, err
	}

	goals.DailyCalories = dailyCaloriesFromMeals(goals.Meals)
	return goals, nil
}

// saveNutritionGoals substitui todos os limites do paciente pelos enviados. O
// front sempre manda o objeto completo, então refeição ausente é limite removido.
func saveNutritionGoals(nutritionistID, patientID uint, goals schemas.NutritionGoalsDTO) error {
	return db.Transaction(func(tx *gorm.DB) error {
		row := schemas.PatientNutritionGoal{
			PatientID:      patientID,
			NutritionistID: nutritionistID,
			Protein:        goals.Protein,
			Carbs:          goals.Carbs,
			Fats:           goals.Fats,
			UpdatedAt:      time.Now().UTC(),
		}
		if err := tx.Table(tables.PatientNutritionGoal).
			Clauses(clause.OnConflict{UpdateAll: true}).
			Create(&row).Error; err != nil {
			return err
		}

		if err := tx.Table(tables.PatientMealCalorieGoal).
			Where("patient_id = ?", patientID).
			Delete(&schemas.PatientMealCalorieGoal{}).Error; err != nil {
			return err
		}

		if len(goals.Meals) == 0 {
			return nil
		}

		meals := make([]schemas.PatientMealCalorieGoal, len(goals.Meals))
		for i, meal := range goals.Meals {
			meals[i] = schemas.PatientMealCalorieGoal{
				PatientID:      patientID,
				MealType:       meal.MealType,
				NutritionistID: nutritionistID,
				Calories:       meal.Calories,
			}
		}
		return tx.Table(tables.PatientMealCalorieGoal).Create(&meals).Error
	})
}

// deleteNutritionGoals apaga os limites que o nutricionista deu ao paciente. Roda
// dentro da transação do desvínculo, para os limites não sobreviverem a ele.
func deleteNutritionGoals(tx *gorm.DB, nutritionistID, patientID uint) error {
	if err := tx.Table(tables.PatientMealCalorieGoal).
		Where("nutritionist_id = ? AND patient_id = ?", nutritionistID, patientID).
		Delete(&schemas.PatientMealCalorieGoal{}).Error; err != nil {
		return err
	}

	return tx.Table(tables.PatientNutritionGoal).
		Where("nutritionist_id = ? AND patient_id = ?", nutritionistID, patientID).
		Delete(&schemas.PatientNutritionGoal{}).Error
}

func GetPatientGoalsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	goals, err := loadNutritionGoals(patientID)
	if err != nil {
		logger.Errorf("error loading patient goals: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading goals")
		return
	}

	sendSuccess(ctx, goals)
}

func UpdatePatientGoalsHandler(ctx *gin.Context) {
	nutritionist := GetAuthedNutritionist(ctx)

	patientID, ok := parsePatientID(ctx)
	if !ok {
		return
	}
	if !verifyPatientOwnership(nutritionist.ID, patientID) {
		sendError(ctx, http.StatusNotFound, "patient not found")
		return
	}

	var request schemas.NutritionGoalsDTO
	if err := ctx.ShouldBindJSON(&request); err != nil {
		sendError(ctx, http.StatusBadRequest, "invalid request body")
		return
	}

	goals, err := validateNutritionGoals(request)
	if err != nil {
		sendError(ctx, http.StatusBadRequest, err.Error())
		return
	}

	if err := saveNutritionGoals(nutritionist.ID, patientID, goals); err != nil {
		logger.Errorf("error saving patient goals: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error saving goals")
		return
	}

	sendSuccess(ctx, goals)
}

// GetMyGoalsHandler devolve ao paciente os limites definidos pelo nutricionista.
// Os limites saem no desvínculo, então não precisa conferir o vínculo aqui.
func GetMyGoalsHandler(ctx *gin.Context) {
	user := GetAuthedUser(ctx)

	goals, err := loadNutritionGoals(user.ID)
	if err != nil {
		logger.Errorf("error loading goals: %v", err.Error())
		sendError(ctx, http.StatusInternalServerError, "error loading goals")
		return
	}

	sendSuccess(ctx, goals)
}
