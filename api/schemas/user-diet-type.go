package schemas

type UserDietType uint8

const (
	Traditional UserDietType = 1
	Vegetarian  UserDietType = 2
	Vegan       UserDietType = 3
)
