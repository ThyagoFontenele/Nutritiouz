package validators

type SaveUserWorkoutRequest struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Series      string `json:"series"`
	Repetitions string `json:"repetitions"`
	Sort        uint   `json:"sort"`
}

func (r *SaveUserWorkoutRequest) Validate() error {
	if r.Title == "" {
		return errParamIsRequired("title", "string")
	}
	if r.Description == "" {
		return errParamIsRequired("description", "string")
	}
	if r.Series == "" {
		return errParamIsRequired("series", "string")
	}
	if r.Repetitions == "" {
		return errParamIsRequired("series", "string")
	}

	return nil
}
