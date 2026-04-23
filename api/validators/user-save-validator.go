package validators

import "github.com/ThyagoFontenele/Nutritiouz/schemas"

type SaveUserRequest struct {
	ID             uint                      `json:"id"`
	Name           string                    `json:"name"`
	Email          string                    `json:"email"`
	Password       string                    `json:"password"`
	Height         int                       `json:"height"`
	Weight         int                       `json:"weight"`
	Gender         schemas.UserGenderType    `json:"gender"`
	CaloriesTarget int                       `json:"caloriesTarget"`
	CaloriesBurned int                       `json:"caloriesBurned"`
	ActivityLevel  schemas.UserActivityLevel `json:"activityLevel"`
	DietType       schemas.UserDietType      `json:"dietType"`
	Goal           schemas.UserGoal          `json:"goal"`
	BirthDate      string                    `json:"birthDate"`
	Allergies      string                    `json:"allergies"`
}

func (r *SaveUserRequest) Validate() error {
	if r.Name == "" {
		return errParamIsRequired("name", "string")
	}
	if r.Email == "" {
		return errParamIsRequired("email", "string")
	}
	if r.Password == "" || len(r.Password) < 6 {
		return errParamIsRequired("password", "string")
	}
	if r.Height <= 0 {
		return errParamIsRequired("height", "float")
	}
	if r.Weight <= 0 {
		return errParamIsRequired("weight", "float")
	}
	if r.BirthDate == "" {
		return errParamIsRequired("birthDate", "1999-01-31")
	}
	if r.Gender < 1 || r.Gender > 3 {
		return errParamIsRequired("gender", "int, gender must be 1 (male) or 2 (female)")
	}
	if r.CaloriesTarget <= 0 {
		return errParamIsRequired("caloriesTarget", "required and must be greater than 0")
	}
	if r.CaloriesBurned < 0 {
		return errParamIsRequired("caloriesBurned", "must be greater than or equal to 0")
	}
	if r.ActivityLevel < 1 || r.ActivityLevel > 3 {
		return errParamIsRequired("activityLevel", "int, activityLevel must be between 1 and 3")
	}
	if r.DietType < 1 || r.DietType > 4 {
		return errParamIsRequired("dietType", "int, dietType must be between 1 and 4")
	}
	if r.Goal < 1 || r.Goal > 3 {
		return errParamIsRequired("goal", "int, goal must be between 1 and 3")
	}

	return nil
}
