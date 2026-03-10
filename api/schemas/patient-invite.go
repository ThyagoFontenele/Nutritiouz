package schemas

import "time"

type InviteStatus uint8

const (
	InvitePending  InviteStatus = 1
	InviteAccepted InviteStatus = 2
	InviteRejected InviteStatus = 3
)

type PatientInvite struct {
	ID             uint         `json:"id"`
	NutritionistID uint         `json:"nutritionistId"`
	UserEmail      string       `json:"userEmail"`
	Status         InviteStatus `json:"status"`
	CreatedAt      time.Time    `json:"createdAt"`
}

type PatientInviteResponse struct {
	ID               uint         `json:"id"`
	NutritionistID   uint         `json:"nutritionistId"`
	NutritionistName string       `json:"nutritionistName"`
	Status           InviteStatus `json:"status"`
	CreatedAt        time.Time    `json:"createdAt"`
}
