package schemas

// FoodMealType marca em quais refeições um alimento se encaixa. É uma bridge N-N
// entre UserFood e o enum MealType, com PK composta (food_id, meal_type). O
// nutricionista define essas tags ao prescrever o alimento; elas ordenam o
// registro em lote do paciente, mas não o restringem.
type FoodMealType struct {
	FoodID   uint     `json:"foodId"`
	MealType MealType `json:"mealType"`
}
