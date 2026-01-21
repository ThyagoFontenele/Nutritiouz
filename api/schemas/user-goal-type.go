package schemas

type UserGoal uint8

const (
	LoseWeight     UserGoal = 1
	MaintainWeight UserGoal = 2
	GainWeight     UserGoal = 3
)
