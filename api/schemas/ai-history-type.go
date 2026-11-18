package schemas

type AIHistoryType uint8

const (
	AIHistoryFoodSuggestion   AIHistoryType = 1
	AIHistoryFoodReplace      AIHistoryType = 2
	AIHistoryFoodCalorieEquiv AIHistoryType = 3
	// Registro de refeição por foto e por descrição. Só entram no histórico
	// quando o paciente salva o resultado (ver UserAiDraft).
	AIHistoryFoodPhoto AIHistoryType = 4
	AIHistoryFoodText  AIHistoryType = 5
)
