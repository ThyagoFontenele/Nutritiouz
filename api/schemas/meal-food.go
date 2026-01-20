package schemas

type MealFood struct {
	MealID   uint `json:"mealId"`
	FoodID   uint `json:"foodId"`
	Quantity int  `json:"quantity"`
}
