package schemas

type UserActivityLevel uint8

const (
	NoActivity       UserActivityLevel = 1
	ModerateActivity UserActivityLevel = 2
	IntenseActivity  UserActivityLevel = 3
)
