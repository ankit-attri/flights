package providers

import (
	"context"
	"flights/internal/domain"
	"fmt"
	"log"
	"math/rand"
	"time"
)

// JetstreamProvider is a JSON-based mock provider
type JetstreamProvider struct {
	retryConfig RetryConfig
}

func NewJetstreamProvider() *JetstreamProvider {
	return &JetstreamProvider{
		retryConfig: DefaultRetryConfig(),
	}
}

func (p *JetstreamProvider) Name() string {
	return "Jetstream"
}

func (p *JetstreamProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	var flights []domain.Flight
	
	err := WithRetry(ctx, p.Name(), p.retryConfig, func() error {
		// Simulate network call
		time.Sleep(time.Duration(40+rand.Intn(80)) * time.Millisecond)
		
		// Simulate occasional failures (10% chance)
		if rand.Float32() < 0.1 {
			return fmt.Errorf("api timeout")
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

func (p *JetstreamProvider) HealthCheck(ctx context.Context) error {
	return nil
}

func (p *JetstreamProvider) generateMockFlights(req domain.SearchRequest) []domain.Flight {
	// Convert to IST timezone
	ist, _ := time.LoadLocation("Asia/Kolkata")
	baseTime := req.DepartDate.In(ist)
	
	return []domain.Flight{
		{
			ID:             fmt.Sprintf("JS-%d-1", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(1 * time.Hour),
			ArrivalTime:    baseTime.Add(4*time.Hour + 15*time.Minute),
			Duration:       195,
			Price:          5899.00,
			Currency:       "INR",
			Airline:        "Jetstream Airways",
			FlightNumber:   "JS501",
			Class:          "economy",
			AvailableSeats: 22,
			Stops:          0,
		},
		{
			ID:             fmt.Sprintf("JS-%d-2", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(6 * time.Hour),
			ArrivalTime:    baseTime.Add(10 * time.Hour),
			Duration:       240,
			Price:          2499.00,
			Currency:       "INR",
			Airline:        "Jetstream Budget",
			FlightNumber:   "JSB102",
			Class:          "economy",
			AvailableSeats: 50,
			Stops:          1,
		},
		{
			ID:             fmt.Sprintf("JS-%d-3", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(8 * time.Hour),
			ArrivalTime:    baseTime.Add(11 * time.Hour),
			Duration:       180,
			Price:          5299.00,
			Currency:       "INR",
			Airline:        "Jetstream Airways",
			FlightNumber:   "JS603",
			Class:          "economy",
			AvailableSeats: 35,
			Stops:          0,
		},
		{
			ID:             fmt.Sprintf("JS-%d-4", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(12 * time.Hour),
			ArrivalTime:    baseTime.Add(15*time.Hour + 30*time.Minute),
			Duration:       210,
			Price:          15499.00,
			Currency:       "INR",
			Airline:        "Jetstream Premier",
			FlightNumber:   "JSP701",
			Class:          "business",
			AvailableSeats: 10,
			Stops:          0,
		},
		{
			ID:             fmt.Sprintf("JS-%d-5", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(18 * time.Hour),
			ArrivalTime:    baseTime.Add(21 * time.Hour),
			Duration:       180,
			Price:          4999.00,
			Currency:       "INR",
			Airline:        "Jetstream Airways",
			FlightNumber:   "JS805",
			Class:          "economy",
			AvailableSeats: 28,
			Stops:          0,
		},
	}
}
