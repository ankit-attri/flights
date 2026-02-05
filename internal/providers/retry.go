package providers

import (
	"context"
	"fmt"
	"log"
	"time"
)

// RetryConfig holds retry mechanism configuration
type RetryConfig struct {
	MaxAttempts int
	InitialDelay time.Duration
	MaxDelay     time.Duration
	Multiplier   float64
}

// DefaultRetryConfig returns sensible defaults for retry
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:  3,
		InitialDelay: 100 * time.Millisecond,
		MaxDelay:     2 * time.Second,
		Multiplier:   2.0,
	}
}

// WithRetry wraps a function with retry logic
func WithRetry(ctx context.Context, providerName string, config RetryConfig, fn func() error) error {
	var lastErr error
	delay := config.InitialDelay

	for attempt := 1; attempt <= config.MaxAttempts; attempt++ {
		// Check context before attempting
		if ctx.Err() != nil {
			return ctx.Err()
		}

		log.Printf("[%s] Attempt %d/%d", providerName, attempt, config.MaxAttempts)
		
		err := fn()
		if err == nil {
			if attempt > 1 {
				log.Printf("[%s] Succeeded on attempt %d", providerName, attempt)
			}
			return nil
		}

		lastErr = err
		log.Printf("[%s] Attempt %d failed: %v", providerName, attempt, err)

		// Don't sleep after the last attempt
		if attempt < config.MaxAttempts {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(delay):
				// Calculate next delay with exponential backoff
				delay = time.Duration(float64(delay) * config.Multiplier)
				if delay > config.MaxDelay {
					delay = config.MaxDelay
				}
			}
		}
	}

	return fmt.Errorf("after %d attempts: %w", config.MaxAttempts, lastErr)
}
