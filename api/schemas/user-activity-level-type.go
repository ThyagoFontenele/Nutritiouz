package schemas

type UserActivityLevel uint8

const (
	Sedentary        UserActivityLevel = 1
	LightlyActive    UserActivityLevel = 2
	ModeratelyActive UserActivityLevel = 3
	VeryActive       UserActivityLevel = 4
)
