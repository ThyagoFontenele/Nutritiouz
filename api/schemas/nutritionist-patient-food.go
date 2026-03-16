package schemas

import "time"

type NutritionistPatientFood struct {
	ID             uint      `json:"id"`
	NutritionistID uint      `json:"nutritionistId"`
	PatientID      uint      `json:"patientId"`
	FoodID         uint      `json:"foodId"`
	CreatedAt      time.Time `json:"createdAt"`
}
