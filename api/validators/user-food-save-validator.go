package validators

type SaveUserFoodRequest struct {
	ID       uint   `json:"id"`
	Name     string `json:"name"`
	Weight   int    `json:"weight"`
	Calories int    `json:"calories"`
	Protein  int    `json:"protein"`
	Carbs    int    `json:"carbs"`
	Fats     int    `json:"fats"`
	Sort     int    `json:"sort"`
	UserID   uint   `json:"userId"`
}

func (r *SaveUserFoodRequest) Validate() error {
	if r.Name == "" {
		return errParamIsRequired("name", "string")
	}
	if r.Weight <= 0 {
		return errParamIsRequired("weight", "int")
	}
	if r.Calories < 0 {
		return errParamIsRequired("calories", "int")
	}
	if r.Protein < 0 {
		return errParamIsRequired("protein", "int")
	}
	if r.Carbs < 0 {
		return errParamIsRequired("carbs", "int")
	}
	if r.Fats < 0 {
		return errParamIsRequired("fats", "int")
	}

	return nil
}
