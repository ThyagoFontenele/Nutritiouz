package schemas

import "time"

type Nutritionist struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Phone     string    `json:"phone"`
	CRN       string    `json:"crn"`
	CreatedAt time.Time `json:"createdAt"`
}

type NutritionistResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Phone     string    `json:"phone"`
	CRN       string    `json:"crn"`
	CreatedAt time.Time `json:"createdAt"`
}

func (n *Nutritionist) ToResponse() NutritionistResponse {
	return NutritionistResponse{
		ID:        n.ID,
		Name:      n.Name,
		Email:     n.Email,
		Phone:     n.Phone,
		CRN:       n.CRN,
		CreatedAt: n.CreatedAt,
	}
}
