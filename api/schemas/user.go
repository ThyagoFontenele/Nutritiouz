package schemas

import (
	"time"
)

type User struct {
	ID             uint              `json:"id"`
	Name           string            `json:"name"`
	Email          string            `json:"email"`
	Password       string            `json:"-"`
	Height         int               `json:"height"`
	Weight         int               `json:"weight"`
	Gender         UserGenderType    `json:"gender"`
	ActivityLevel  UserActivityLevel `json:"activityLevel"`
	Goal           UserGoal          `json:"goal"`
	DietType       UserDietType      `json:"dietType"`
	CaloriesTarget int               `json:"caloriesTarget"`
	CaloriesBurned int               `json:"caloriesBurned"`
	Allergies      string            `json:"allergies"`
	Country        string            `json:"country"`
	BirthDate      time.Time         `json:"birthDate"`
	CreatedAt      time.Time         `json:"createdAt"`
}

type UserResponse struct {
	ID             uint              `json:"id"`
	Name           string            `json:"name"`
	Email          string            `json:"email"`
	Height         int               `json:"height"`
	Weight         int               `json:"weight"`
	Gender         UserGenderType    `json:"gender"`
	DietType       UserDietType      `json:"dietType"`
	ActivityLevel  UserActivityLevel `json:"activityLevel"`
	Goal           UserGoal          `json:"goal"`
	CaloriesTarget int               `json:"caloriesTarget"`
	CaloriesBurned int               `json:"caloriesBurned"`
	Allergies      string            `json:"allergies"`
	Country        string            `json:"country"`
	BirthDate      time.Time         `json:"birthDate"`
	CreatedAt      time.Time         `json:"createdAt"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:             u.ID,
		Name:           u.Name,
		Email:          u.Email,
		Height:         u.Height,
		Weight:         u.Weight,
		Gender:         u.Gender,
		DietType:       u.DietType,
		ActivityLevel:  u.ActivityLevel,
		CaloriesTarget: u.CaloriesTarget,
		CaloriesBurned: u.CaloriesBurned,
		Goal:           u.Goal,
		Allergies:      u.Allergies,
		Country:        u.Country,
		BirthDate:      u.BirthDate,
		CreatedAt:      u.CreatedAt,
	}
}
