package validators

type SaveUserWorkoutRequest struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Sort        uint   `json:"sort"`
}

func (r *SaveUserWorkoutRequest) Validate() error {
	if r.Title == "" {
		return errParamIsRequired("title", "string")
	}
	if r.Description == "" {
		return errParamIsRequired("description", "string")
	}

	return nil
}
