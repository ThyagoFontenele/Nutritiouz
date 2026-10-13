package handler

import (
	"testing"

	"github.com/ThyagoFontenele/Nutritiouz/schemas"
)

// Testes dos limites do nutricionista. A validação é pura; os demais
// reaproveitam o TestMain, o requireDB e o newFixture de
// ai-feedback-handler_test.go.

func intPtr(v int) *int {
	return &v
}

func allMeals(breakfast, lunch, snack, dinner int) []schemas.MealCalorieGoalDTO {
	return []schemas.MealCalorieGoalDTO{
		{MealType: schemas.MealTypeBreakfast, Calories: breakfast},
		{MealType: schemas.MealTypeLunch, Calories: lunch},
		{MealType: schemas.MealTypeSnack, Calories: snack},
		{MealType: schemas.MealTypeDinner, Calories: dinner},
	}
}

func TestValidateNutritionGoalsAcceptsEmpty(t *testing.T) {
	goals, err := validateNutritionGoals(schemas.NutritionGoalsDTO{})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if goals.Meals == nil {
		t.Error("Meals deveria ser [] e não nil")
	}
	if goals.DailyCalories != nil {
		t.Errorf("sem refeições não há limite do dia, veio %d", *goals.DailyCalories)
	}
}

func TestValidateNutritionGoalsSortsMeals(t *testing.T) {
	goals, err := validateNutritionGoals(schemas.NutritionGoalsDTO{
		Protein: intPtr(120),
		Meals: []schemas.MealCalorieGoalDTO{
			{MealType: schemas.MealTypeDinner, Calories: 500},
			{MealType: schemas.MealTypeBreakfast, Calories: 400},
		},
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if goals.Meals[0].MealType != schemas.MealTypeBreakfast || goals.Meals[1].MealType != schemas.MealTypeDinner {
		t.Errorf("refeições fora de ordem: %+v", goals.Meals)
	}
}

func TestValidateNutritionGoalsDerivesDailyCalories(t *testing.T) {
	// O dailyCalories enviado é ignorado: o limite do dia sai das refeições.
	partial, err := validateNutritionGoals(schemas.NutritionGoalsDTO{
		DailyCalories: intPtr(9999),
		Meals:         allMeals(400, 700, 200, 600)[:3],
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if partial.DailyCalories != nil {
		t.Errorf("com uma refeição sem limite não há limite do dia, veio %d", *partial.DailyCalories)
	}

	full, err := validateNutritionGoals(schemas.NutritionGoalsDTO{
		DailyCalories: intPtr(9999),
		Meals:         allMeals(400, 700, 200, 600),
	})
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if full.DailyCalories == nil || *full.DailyCalories != 1900 {
		t.Errorf("dailyCalories = %v, esperado a soma 1900", full.DailyCalories)
	}
}

func TestValidateNutritionGoalsRejectsInvalid(t *testing.T) {
	cases := map[string]schemas.NutritionGoalsDTO{
		"proteína negativa":  {Protein: intPtr(-1)},
		"carboidrato zero":   {Carbs: intPtr(0)},
		"gordura acima":      {Fats: intPtr(maxMacroGoal + 1)},
		"tipo de refeição 0": {Meals: []schemas.MealCalorieGoalDTO{{MealType: 0, Calories: 300}}},
		"tipo de refeição 5": {Meals: []schemas.MealCalorieGoalDTO{{MealType: 5, Calories: 300}}},
		"refeição sem kcal":  {Meals: []schemas.MealCalorieGoalDTO{{MealType: schemas.MealTypeLunch, Calories: 0}}},
		"refeição acima":     {Meals: []schemas.MealCalorieGoalDTO{{MealType: schemas.MealTypeLunch, Calories: maxCaloriesGoal + 1}}},
		"refeição duplicada": {Meals: []schemas.MealCalorieGoalDTO{
			{MealType: schemas.MealTypeLunch, Calories: 300},
			{MealType: schemas.MealTypeLunch, Calories: 400},
		}},
	}

	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := validateNutritionGoals(in); err == nil {
				t.Error("esperava erro de validação")
			}
		})
	}
}

func TestLoadNutritionGoalsWithoutRowsIsEmpty(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)

	goals, err := loadNutritionGoals(f.patientID)
	if err != nil {
		t.Fatalf("lendo limites: %v", err)
	}
	if goals.DailyCalories != nil || goals.Protein != nil || goals.Carbs != nil || goals.Fats != nil {
		t.Errorf("esperava tudo nulo, veio %+v", goals)
	}
	if goals.Meals == nil || len(goals.Meals) != 0 {
		t.Errorf("esperava Meals = [], veio %#v", goals.Meals)
	}
}

func TestSaveNutritionGoalsReplacesEverything(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)

	first := schemas.NutritionGoalsDTO{
		Protein: intPtr(110),
		Carbs:   intPtr(200),
		Fats:    intPtr(60),
		Meals:   allMeals(400, 700, 200, 600),
	}
	if err := saveNutritionGoals(f.nutritionistID, f.patientID, first); err != nil {
		t.Fatalf("salvando limites: %v", err)
	}

	goals, err := loadNutritionGoals(f.patientID)
	if err != nil {
		t.Fatalf("lendo limites: %v", err)
	}
	if goals.DailyCalories == nil || *goals.DailyCalories != 1900 {
		t.Errorf("dailyCalories = %v, esperado a soma 1900", goals.DailyCalories)
	}

	// Segundo save tira os macros e deixa só o jantar: sem as quatro
	// refeições, o limite do dia some.
	second := schemas.NutritionGoalsDTO{
		Meals: []schemas.MealCalorieGoalDTO{{MealType: schemas.MealTypeDinner, Calories: 600}},
	}
	if err := saveNutritionGoals(f.nutritionistID, f.patientID, second); err != nil {
		t.Fatalf("salvando limites de novo: %v", err)
	}

	goals, err = loadNutritionGoals(f.patientID)
	if err != nil {
		t.Fatalf("lendo limites: %v", err)
	}
	if goals.DailyCalories != nil {
		t.Errorf("dailyCalories = %d, esperado nulo", *goals.DailyCalories)
	}
	if goals.Protein != nil || goals.Carbs != nil || goals.Fats != nil {
		t.Errorf("macros deveriam ter sido removidos: %+v", goals)
	}
	if len(goals.Meals) != 1 || goals.Meals[0].MealType != schemas.MealTypeDinner || goals.Meals[0].Calories != 600 {
		t.Errorf("refeições = %+v, esperado só o jantar com 600", goals.Meals)
	}
}

func TestUnlinkPatientDeletesNutritionGoals(t *testing.T) {
	requireDB(t)
	f := newFixture(t, 0)

	goals := schemas.NutritionGoalsDTO{
		Protein: intPtr(120),
		Meals:   allMeals(400, 700, 200, 600),
	}
	if err := saveNutritionGoals(f.nutritionistID, f.patientID, goals); err != nil {
		t.Fatalf("salvando limites: %v", err)
	}

	if err := unlinkPatient(f.nutritionistID, f.patientID); err != nil {
		t.Fatalf("desvinculando: %v", err)
	}

	after, err := loadNutritionGoals(f.patientID)
	if err != nil {
		t.Fatalf("lendo limites: %v", err)
	}
	if after.DailyCalories != nil || after.Protein != nil || len(after.Meals) != 0 {
		t.Errorf("limites deveriam sair com o desvínculo, veio %+v", after)
	}
}
