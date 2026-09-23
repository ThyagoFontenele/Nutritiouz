package schemas

type AIHistoryType uint8

const (
	AIHistoryFoodSuggestion   AIHistoryType = 1
	AIHistoryFoodReplace      AIHistoryType = 2
	AIHistoryFoodCalorieEquiv AIHistoryType = 3
	AIHistoryFoodPhoto        AIHistoryType = 4
)
