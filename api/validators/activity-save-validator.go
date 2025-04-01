package validators

type SaveActivityRequest struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Series      string `json:"series"`
	Repetitions string `json:"repetitions"`
}

func (r *SaveActivityRequest) Validate() error {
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
