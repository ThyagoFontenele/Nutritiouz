package schemas

type MealType uint8

const (
	MealTypeBreakfast MealType = 1
	MealTypeLunch     MealType = 2
	MealTypeSnack     MealType = 3
	MealTypeDinner    MealType = 4
)
