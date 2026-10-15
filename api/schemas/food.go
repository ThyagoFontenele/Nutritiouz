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
	CreatedBy uint      `json:"createdBy"`
	CreatedAt time.Time `json:"createdAt"`
}

type FoodDTO struct {
	ID             uint   `json:"id"`
	Name           string `json:"name"`
	Weight         int    `json:"weight"`
	Calories       int    `json:"calories"`
	Protein        int    `json:"protein"`
	Carbs          int    `json:"carbs"`
	Fats           int    `json:"fats"`
	Quantity       int    `json:"quantity"`
	ByNutritionist bool   `json:"byNutritionist"`
	// MealTypes são as tags de refeição definidas pelo NUTRICIONISTA (bridge
	// FoodMealType). Nil quando não carregadas; ver attachMealTypes.
	MealTypes MealTypeList `json:"mealTypes"`
	// UsedInMealTypes são as refeições em que o PRÓPRIO paciente já registrou este
	// alimento, derivadas do histórico (MealFood → UserDayMeal.type). Distinguir da
	// tag do nutri é o que dá a ordem de 3 níveis no registro em lote. Ver
	// attachUsedMealTypes.
	UsedInMealTypes MealTypeList `json:"usedInMealTypes"`
	// SubstituteIDs são os alimentos que o nutricionista ligou a este como
	// substituições, só na lista de alimentos do paciente vista por ele. Ver
	// attachSubstituteIDs. Fora do GORM: não é coluna, e os Scan para FoodDTO
	// não devem tentar parseá-lo como relação.
	SubstituteIDs []uint `gorm:"-" json:"substituteIds,omitempty"`
}

func (f *UserFood) ToResponse(quantity int) FoodDTO {
	return FoodDTO{
		ID:       f.ID,
		Name:     f.Name,
		Weight:   f.Weight,
		Calories: f.Calories,
		Protein:  f.Protein,
		Carbs:    f.Carbs,
		Fats:     f.Fats,
		Quantity: quantity,
	}
}
