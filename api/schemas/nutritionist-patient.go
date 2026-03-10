package schemas

import "time"

type NutritionistPatient struct {
	NutritionistID uint      `json:"nutritionistId"`
	UserID         uint      `json:"userId"`
	CreatedAt      time.Time `json:"createdAt"`
}
