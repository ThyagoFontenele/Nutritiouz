package schemas

import (
	"time"
)

type User struct {
	ID              uint      `json:"id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Password        string    `json:"password"`
	Height          float32   `json:"height"`
	Weight          float32   `json:"weight"`
	Description     string    `json:"description"`
	Allergies       string    `json:"allergies"`
	DietPreferences string    `json:"dietPreferences"`
	BirthDate       time.Time `json:"birthDate"`
	CreatedAt       time.Time `json:"createdAt"`
}

type UserResponse struct {
	ID              uint      `json:"id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Height          float32   `json:"height"`
	Weight          float32   `json:"weight"`
	Description     string    `json:"description"`
	Allergies       string    `json:"allergies"`
	DietPreferences string    `json:"dietPreferences"`
	BirthDate       time.Time `json:"birthDate"`
	CreatedAt       time.Time `json:"createdAt"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:              u.ID,
		Name:            u.Name,
		Email:           u.Email,
		Height:          u.Height,
		Weight:          u.Weight,
		Description:     u.Description,
		Allergies:       u.Allergies,
		DietPreferences: u.DietPreferences,
		BirthDate:       u.BirthDate,
		CreatedAt:       u.CreatedAt,
	}
}
