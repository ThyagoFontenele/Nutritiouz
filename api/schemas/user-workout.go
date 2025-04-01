package schemas

import "time"

type UserWorkout struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Sort        uint      `json:"sort"`
	CreatedBy   uint      `json:"createdBy"`
	CreatedAt   time.Time `json:"createdAt"`
}

type WorkoutActivity struct {
	WorkoutId  uint `json:"workoutId"`
	ActivityId uint `json:"activityId"`
	Sort       uint `json:"sort"`
}
