package ai

import (
	"context"
	"time"
)

func Retry(ctx context.Context, attempts int, fn func() (string, error)) (string, error) {
	var err error
	for i := 0; i < attempts; i++ {
		var result string
		result, err = fn()
		if err == nil {
			return result, nil
		}
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(i+1) * time.Second):
		}
	}
	return "", err
}
