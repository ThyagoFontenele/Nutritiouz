package schemas

import "time"

type UserDayMeal struct {
	ID     uint      `json:"id"`
	Type   MealType  `json:"type"`
	UserID uint      `json:"userId"`
	Day    time.Time `json:"day"`
}

type UserDayMealResponse struct {
	ID    uint      `json:"id"`
	Type  MealType  `json:"type"`
	Foods []FoodDTO `json:"foods"`
	Day   time.Time `json:"day"`
}
