package schemas

import "time"

// PatientNutritionGoal guarda os valores diários de macronutrientes que o
// nutricionista definiu para o paciente. Cada coluna é opcional: NULL quer dizer
// "não definido", e o app do paciente esconde o que não foi definido. O limite
// de calorias do dia não é gravado: é a soma dos limites das refeições.
type PatientNutritionGoal struct {
	PatientID      uint `gorm:"primaryKey" json:"patientId"`
	NutritionistID uint `json:"nutritionistId"`
	Protein        *int `json:"protein"`
	Carbs          *int `json:"carbs"`
	Fats           *int `json:"fats"`
	// Gravado em UTC pelo handler; sem autoUpdateTime o upsert usa esse valor.
	UpdatedAt time.Time `gorm:"autoUpdateTime:false" json:"updatedAt"`
}

// PatientMealCalorieGoal é o limite de calorias de uma refeição do paciente, no
// máximo uma por tipo de refeição (PK patient_id, meal_type).
type PatientMealCalorieGoal struct {
	PatientID      uint     `gorm:"primaryKey" json:"patientId"`
	MealType       MealType `gorm:"primaryKey" json:"mealType"`
	NutritionistID uint     `json:"nutritionistId"`
	Calories       int      `json:"calories"`
}

type MealCalorieGoalDTO struct {
	MealType MealType `json:"mealType"`
	Calories int      `json:"calories"`
}

// NutritionGoalsDTO é o formato trocado com o front, tanto pelo nutricionista
// quanto pelo paciente. Campos nulos e refeições ausentes são valores não
// definidos. Meals nunca é nil, para serializar como [].
//
// DailyCalories só sai: é a soma dos limites das quatro refeições, e fica nulo
// enquanto alguma refeição não tiver limite (o paciente segue com a estimativa
// dele, User.CaloriesBurned). O que vier no PUT é ignorado.
type NutritionGoalsDTO struct {
	DailyCalories *int                 `json:"dailyCalories"`
	Protein       *int                 `json:"protein"`
	Carbs         *int                 `json:"carbs"`
	Fats          *int                 `json:"fats"`
	Meals         []MealCalorieGoalDTO `json:"meals"`
}
