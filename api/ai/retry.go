package ai

import (
	"context"
	"time"

	"github.com/ThyagoFontenele/Nutritiouz/config"
)

func Retry(ctx context.Context, attempts int, fn func() (string, error)) (string, error) {
	var err error
	logger := config.NewLogger("retry")

	for i := 0; i < attempts; i++ {
		var result string
		result, err = fn()
		if err == nil {
			return result, nil
		}
		logger.Error(err)
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(i+1) * time.Second):
		}
	}

	return "", err
}
