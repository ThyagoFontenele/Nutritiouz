package schemas

import "time"

type UserFood struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Weight    int       `json:"weight"`
	Calories  int       `json:"calories"`
	Protein   int       `json:"protein"`
	Carbs     int       `json:"carbs"`
	Fats      int       `json:"fats"`
	Sort      int       `json:"sort"`
	UserID    uint      `json:"userId"`
	CreatedAt time.Time `json:"createdAt"`
}

type UserFoodResponse struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Weight    int       `json:"weight"`
	Calories  int       `json:"calories"`
	Protein   int       `json:"protein"`
	Carbs     int       `json:"carbs"`
	Fats      int       `json:"fats"`
	Sort      int       `json:"sort"`
	UserID    uint      `json:"userId"`
	CreatedAt time.Time `json:"createdAt"`
}

func (uf *UserFood) ToResponse() UserFoodResponse {
	return UserFoodResponse{
		ID:        uf.ID,
		Name:      uf.Name,
		Weight:    uf.Weight,
		Calories:  uf.Calories,
		Protein:   uf.Protein,
		Carbs:     uf.Carbs,
		Fats:      uf.Fats,
		Sort:      uf.Sort,
		UserID:    uf.UserID,
		CreatedAt: uf.CreatedAt,
	}
}
