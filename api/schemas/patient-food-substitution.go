package schemas

import "time"

// PatientFoodSubstitution liga dois alimentos que o nutricionista prescreveu ao
// paciente como substituíveis entre si. A ligação é de mão dupla e é gravada
// nos dois sentidos (carne → peixe e peixe → carne), para a leitura de um
// alimento ser só `WHERE food_id = ?`. Vale só para aquele paciente: o mesmo
// par de alimentos não vira substituição de outro paciente.
type PatientFoodSubstitution struct {
	PatientID      uint `gorm:"primaryKey"`
	FoodID         uint `gorm:"primaryKey"`
	SubstituteID   uint `gorm:"primaryKey"`
	NutritionistID uint
	CreatedAt      time.Time
}

// FoodSubstitutesRequest é o corpo do POST que liga alimentos como
// substituições de outro.
type FoodSubstitutesRequest struct {
	FoodIDs []uint `json:"foodIds"`
}

// FoodSubstitutesResponse devolve as substituições de um alimento como ficaram
// gravadas.
type FoodSubstitutesResponse struct {
	SubstituteIDs []uint `json:"substituteIds"`
}

// FoodSubstitutesDTO são as substituições de um alimento, como o paciente as vê.
type FoodSubstitutesDTO struct {
	FoodID      uint      `json:"foodId"`
	Substitutes []FoodDTO `json:"substitutes"`
}
