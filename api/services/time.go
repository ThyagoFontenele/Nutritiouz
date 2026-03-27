package services

import "time"

func GetCurrentTime() time.Time {
	return time.Now().UTC()
}
