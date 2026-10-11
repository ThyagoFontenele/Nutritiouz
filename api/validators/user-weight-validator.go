package validators

// UpdateWeightRequest é o corpo do PUT /user/weight. A meta calórica vem junto
// porque o cliente a recalcula a partir do peso (Mifflin-St Jeor), como faz na
// edição do perfil; zero mantém a meta atual.
type UpdateWeightRequest struct {
	Weight         float64 `json:"weight"`
	CaloriesBurned int     `json:"caloriesBurned"`
}

func (r *UpdateWeightRequest) Validate() error {
	if r.Weight <= 0 {
		return errParamIsRequired("weight", "float")
	}
	if r.CaloriesBurned < 0 {
		return errParamIsRequired("caloriesBurned", "int, must not be negative")
	}

	return nil
}
