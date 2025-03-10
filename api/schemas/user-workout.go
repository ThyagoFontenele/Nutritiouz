package schemas

import "time"

type UserWorkout struct {
	ID          uint      `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Series      string    `json:"series"`
	Repetitions string    `json:"repetitions"`
	Sort        uint      `json:"sort"`
	CreatedBy   uint      `json:"createdBy"`
	CreatedAt   time.Time `json:"createdAt"`
}

type UserWorkoutResponse struct {
	ID          uint   `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Series      string `json:"series"`
	Repetitions string `json:"repetitions"`
	Sort        uint   `json:"sort"`
}

func (w *UserWorkout) ToResponse() UserWorkoutResponse {
	return UserWorkoutResponse{
		ID:          w.ID,
		Title:       w.Title,
		Description: w.Description,
		Series:      w.Series,
		Repetitions: w.Repetitions,
		Sort:        w.Sort,
	}
}
