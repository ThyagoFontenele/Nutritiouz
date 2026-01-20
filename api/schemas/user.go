package schemas

import (
	"time"
)

type User struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Password    string    `json:"-"`
	Height      int       `json:"height"`
	Weight      int       `json:"weight"`
	Gender      uint8     `json:"gender"`
	Description string    `json:"description"`
	Allergies   string    `json:"allergies"`
	Preferences string    `json:"preferences"`
	Country     string    `json:"country"`
	BirthDate   time.Time `json:"birthDate"`
	CreatedAt   time.Time `json:"createdAt"`
}

type UserResponse struct {
	ID          uint      `json:"id"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	Height      int       `json:"height"`
	Weight      int       `json:"weight"`
	Gender      uint8     `json:"gender"`
	Description string    `json:"description"`
	Allergies   string    `json:"allergies"`
	Preferences string    `json:"preferences"`
	Country     string    `json:"country"`
	BirthDate   time.Time `json:"birthDate"`
	CreatedAt   time.Time `json:"createdAt"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:          u.ID,
		Name:        u.Name,
		Email:       u.Email,
		Height:      u.Height,
		Weight:      u.Weight,
		Gender:      u.Gender,
		Description: u.Description,
		Allergies:   u.Allergies,
		Preferences: u.Preferences,
		Country:     u.Country,
		BirthDate:   u.BirthDate,
		CreatedAt:   u.CreatedAt,
	}
}
