package providers

import (
	"context"
	"flights/internal/domain"
	"fmt"
	"log"
	"math/rand"
	"time"
)

// AirglideProvider is a JSON-based mock provider
type AirglideProvider struct {
	retryConfig RetryConfig
}

func NewAirglideProvider() *AirglideProvider {
	return &AirglideProvider{
		retryConfig: DefaultRetryConfig(),
	}
}

func (p *AirglideProvider) Name() string {
	return "Airglide"
}

func (p *AirglideProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	var flights []domain.Flight
	
	err := WithRetry(ctx, p.Name(), p.retryConfig, func() error {
		// Simulate network call
		time.Sleep(time.Duration(60+rand.Intn(90)) * time.Millisecond)
		
		// Simulate occasional failures (10% chance)
		if rand.Float32() < 0.1 {
			return fmt.Errorf("service unavailable")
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

func (p *AirglideProvider) HealthCheck(ctx context.Context) error {
	return nil
}

func (p *AirglideProvider) generateMockFlights(req domain.SearchRequest) []domain.Flight {
	// Convert to IST timezone
	ist, _ := time.LoadLocation("Asia/Kolkata")
	baseTime := req.DepartDate.In(ist)
	
	return []domain.Flight{
		{
			ID:             fmt.Sprintf("AG-%d-1", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(3 * time.Hour),
			ArrivalTime:    baseTime.Add(6*time.Hour + 20*time.Minute),
			Duration:       200,
			Price:          5699.00,
			Currency:       "INR",
			Airline:        "Airglide International",
			FlightNumber:   "AG1001",
			Class:          "economy",
			AvailableSeats: 40,
			Stops:          0,
		},
		{
			ID:             fmt.Sprintf("AG-%d-2", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(7 * time.Hour),
			ArrivalTime:    baseTime.Add(11*time.Hour + 15*time.Minute),
			Duration:       255,
			Price:          4199.00,
			Currency:       "INR",
			Airline:        "Airglide Economy",
			FlightNumber:   "AGE202",
			Class:          "economy",
			AvailableSeats: 60,
			Stops:          1,
		},
		{
			ID:             fmt.Sprintf("AG-%d-3", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(9 * time.Hour),
			ArrivalTime:    baseTime.Add(12*time.Hour + 10*time.Minute),
			Duration:       190,
			Price:          6099.00,
			Currency:       "INR",
			Airline:        "Airglide International",
			FlightNumber:   "AG1103",
			Class:          "economy",
			AvailableSeats: 25,
			Stops:          0,
		},
		{
			ID:             fmt.Sprintf("AG-%d-4", time.Now().Unix()),
			Provider:       p.Name(),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(15 * time.Hour),
			ArrivalTime:    baseTime.Add(18 * time.Hour),
			Duration:       180,
			Price:          17999.00,
			Currency:       "INR",
			Airline:        "Airglide Premium",
			FlightNumber:   "AGP501",
			Class:          "business",
			AvailableSeats: 12,
			Stops:          0,
		},
	}
}
