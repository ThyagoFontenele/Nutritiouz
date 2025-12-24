package validators

type SaveUserRequest struct {
	ID          uint    `json:"id"`
	Name        string  `json:"name"`
	Email       string  `json:"email"`
	Password    string  `json:"password"`
	Height      float32 `json:"height"`
	Weight      float32 `json:"weight"`
	BirthDate   string  `json:"birthDate"`
	Description string  `json:"description"`
	Allergies   string  `json:"allergies"`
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
	if r.Height == 0 {
		return errParamIsRequired("height", "float")
	}
	if r.Weight == 0 {
		return errParamIsRequired("weight", "float")
	}
	if r.BirthDate == "" {
		return errParamIsRequired("birthDate", "1999-01-31")
	}
	if r.Description == "" {
		return errParamIsRequired("description", "string")
	}
	if r.Allergies == "" {
		return errParamIsRequired("allergies", "string")
	}

	return nil
}
