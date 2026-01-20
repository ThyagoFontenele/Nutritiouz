package validators

type SaveUserRequest struct {
	ID          uint   `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Password    string `json:"password"`
	Height      int    `json:"height"`
	Weight      int    `json:"weight"`
	Gender      uint8  `json:"gender"`
	BirthDate   string `json:"birthDate"`
	Description string `json:"description"`
	Allergies   string `json:"allergies"`
	Preferences string `json:"preferences"`
	Country     string `json:"country"`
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
	if r.Country == "" {
		return errParamIsRequired("country", "string")
	}
	if r.Gender < 1 || r.Gender > 3 {
		return errParamIsRequired("gender", "int, gender must be 1 (male) or 2 (female)")
	}

	return nil
}
