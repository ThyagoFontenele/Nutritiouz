package ai

import (
	"context"
	"errors"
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

		// Erros definitivos da API (400/401/403/404...) não passam ao retentar.
		var apiErr *APIError
		if errors.As(err, &apiErr) && !apiErr.Retryable() {
			return "", err
		}
		if errors.Is(err, ErrResponseTruncated) {
			return "", err
		}

		// Sem espera após a última tentativa.
		if i == attempts-1 {
			break
		}

		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Duration(i+1) * time.Second):
		}
	}

	return "", err
}
