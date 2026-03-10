package validators

type SaveNutritionistRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
	Phone    string `json:"phone"`
	CRN      string `json:"crn"`
}

func (r *SaveNutritionistRequest) Validate() error {
	if r.Name == "" {
		return errParamIsRequired("name", "string")
	}
	if r.Email == "" {
		return errParamIsRequired("email", "string")
	}
	if r.Password == "" || len(r.Password) < 6 {
		return errParamIsRequired("password", "string, min 6 characters")
	}
	if r.Phone == "" {
		return errParamIsRequired("phone", "string")
	}
	if r.CRN == "" {
		return errParamIsRequired("crn", "string")
	}
	return nil
}
