package schemas

import "time"

type Activity struct {
	ID           uint      `json:"id"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	Series       string    `json:"series"`
	Repetitions  string    `json:"repetitions"`
	WeightRecord float32   `json:"weightRecord"`
	VideoUrl     string    `json:"videoUrl"`
	CreatedBy    uint      `json:"createdBy"`
	CreatedAt    time.Time `json:"createdAt"`
}
