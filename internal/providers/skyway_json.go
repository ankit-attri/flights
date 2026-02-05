package providers

import (
	"context"
	"flights/internal/domain"
	"fmt"
	"log"
	"math/rand"
	"time"
)

// SkywayProvider is a JSON-based mock provider
type SkywayProvider struct {
	retryConfig RetryConfig
}

func NewSkywayProvider() *SkywayProvider {
	return &SkywayProvider{
		retryConfig: DefaultRetryConfig(),
	}
}

func (p *SkywayProvider) Name() string {
	return "Skyway"
}

func (p *SkywayProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	var flights []domain.Flight
	
	err := WithRetry(ctx, p.Name(), p.retryConfig, func() error {
		// Simulate network call
		time.Sleep(time.Duration(50+rand.Intn(100)) * time.Millisecond)
		
		// Simulate occasional failures (10% chance)
		if rand.Float32() < 0.1 {
			return fmt.Errorf("temporary network error")
		}
		
		log.Printf("[%s] Searching flights from %s to %s", p.Name(), req.Origin, req.Destination)
		flights = p.generateMockFlights(req)
		return nil
	})
	
	if err != nil {
		return nil, fmt.Errorf("%s search failed: %w", p.Name(), err)
	}
	
	return flights, nil
}

func (p *SkywayProvider) HealthCheck(ctx context.Context) error {
	return nil
}

func (p *SkywayProvider) generateMockFlights(req domain.SearchRequest) []domain.Flight {
	// Convert to IST timezone
	ist, _ := time.LoadLocation("Asia/Kolkata")
	baseTime := req.DepartDate.In(ist)
	
	return []domain.Flight{
		{
			ID:             fmt.Sprintf("SW-%d-1", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(2 * time.Hour),
			ArrivalTime:    baseTime.Add(5 * time.Hour),
			Duration:       180,
			Price:          5499.00,
			Currency:       "INR",
			Airline:        "Skyway Airlines",
			FlightNumber:   "SW101",
			Class:          "economy",
			AvailableSeats: 45,
			Stops:          0,
		},
		{
			ID:             fmt.Sprintf("SW-%d-2", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(5 * time.Hour),
			ArrivalTime:    baseTime.Add(8*time.Hour + 30*time.Minute),
			Duration:       210,
			Price:          4299.00,
			Currency:       "INR",
			Airline:        "Skyway Airlines",
			FlightNumber:   "SW205",
			Class:          "economy",
			AvailableSeats: 12,
			Stops:          1,
		},
		{
			ID:             fmt.Sprintf("SW-%d-3", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(10 * time.Hour),
			ArrivalTime:    baseTime.Add(13 * time.Hour),
			Duration:       180,
			Price:          12499.00,
			Currency:       "INR",
			Airline:        "Skyway Airlines",
			FlightNumber:   "SW310",
			Class:          "business",
			AvailableSeats: 8,
			Stops:          0,
		},
		{
			ID:             fmt.Sprintf("SW-%d-4", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(14 * time.Hour),
			ArrivalTime:    baseTime.Add(17 * time.Hour),
			Duration:       180,
			Price:          5199.00,
			Currency:       "INR",
			Airline:        "Skyway Express",
			FlightNumber:   "SWX420",
			Class:          "economy",
			AvailableSeats: 30,
			Stops:          0,
		},
	}
}
