package providers

import (
	"context"
	"flights/internal/domain"
)

// Provider defines the interface that all flight providers must implement
type Provider interface {
	// Name returns the provider name
	Name() string
	
	// Search performs a flight search
	Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error)
	
	// HealthCheck verifies if the provider is available
	HealthCheck(ctx context.Context) error
}
