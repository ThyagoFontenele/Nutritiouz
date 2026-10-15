package schemas

import "time"

// MealNoteMaxLength limita a anotação de uma refeição. Quebras de linha são
// permitidas; o front mostra o texto como está (sem HTML nem markdown).
const MealNoteMaxLength = 2000

// PatientMealNote é a anotação do nutricionista sobre como o paciente deve montar
// uma refeição (ex.: "100g de proteína; 60g de arroz ou macarrão"), no máximo
// uma por tipo de refeição (PK patient_id, meal_type). Refeição sem linha aqui =
// sem anotação. Independe do limite de calorias da refeição.
type PatientMealNote struct {
	PatientID      uint     `gorm:"primaryKey" json:"patientId"`
	MealType       MealType `gorm:"primaryKey" json:"mealType"`
	NutritionistID uint     `json:"nutritionistId"`
	Notes          string   `json:"notes"`
	// Gravado em UTC pelo handler; sem autoUpdateTime o upsert usa esse valor.
	UpdatedAt time.Time `gorm:"autoUpdateTime:false" json:"updatedAt"`
}

// MealNoteDTO é a anotação de uma refeição trocada com o front, tanto pelo
// nutricionista quanto pelo paciente.
type MealNoteDTO struct {
	MealType MealType `json:"mealType"`
	Notes    string   `json:"notes"`
}

// MealNoteRequest é o corpo do PUT de uma refeição. Texto vazio (ou só espaços)
// remove a anotação.
type MealNoteRequest struct {
	Notes string `json:"notes"`
}
