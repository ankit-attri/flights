package providers

import (
	"context"
	"encoding/xml"
	"flights/internal/domain"
	"fmt"
	"log"
	"math/rand"
	"time"
)

// SkyrouteProvider is an XML-based mock provider
type SkyrouteProvider struct {
	retryConfig RetryConfig
}

func NewSkyrouteProvider() *SkyrouteProvider {
	return &SkyrouteProvider{
		retryConfig: DefaultRetryConfig(),
	}
}

func (p *SkyrouteProvider) Name() string {
	return "Skyroute"
}

// XML structures for parsing (different format from Cloudwings)
type SkyrouteResponse struct {
	XMLName       xml.Name         `xml:"AvailabilityResponse"`
	FlightOptions []SkyrouteOption `xml:"FlightOption"`
}

type SkyrouteOption struct {
	OptionID       string  `xml:"OptionID,attr"`
	Departure      string  `xml:"Departure>Airport"`
	Arrival        string  `xml:"Arrival>Airport"`
	DepartDateTime string  `xml:"Departure>DateTime"`
	ArriveDateTime string  `xml:"Arrival>DateTime"`
	TotalMinutes   int     `xml:"JourneyTime"`
	FareAmount     float64 `xml:"Pricing>TotalFare"`
	FareCurrency   string  `xml:"Pricing>Currency"`
	OperatingCarrier string `xml:"OperatingCarrier>Name"`
	FlightCode     string  `xml:"OperatingCarrier>Code"`
	ServiceClass   string  `xml:"ServiceClass"`
	Capacity       int     `xml:"AvailableCapacity"`
	Connections    int     `xml:"Connections"`
}

func (p *SkyrouteProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	var flights []domain.Flight
	
	err := WithRetry(ctx, p.Name(), p.retryConfig, func() error {
		// Simulate network call
		time.Sleep(time.Duration(55+rand.Intn(95)) * time.Millisecond)
		
		// Simulate occasional failures (10% chance)
		if rand.Float32() < 0.1 {
			return fmt.Errorf("connection refused")
		}
		
		log.Printf("[%s] Searching flights from %s to %s", p.Name(), req.Origin, req.Destination)
		
		// Simulate XML response parsing
		xmlFlights := p.generateMockXMLFlights(req)
		flights = p.convertXMLToFlights(xmlFlights)
		return nil
	})
	
	if err != nil {
		return nil, fmt.Errorf("%s search failed: %w", p.Name(), err)
	}
	
	return flights, nil
}

func (p *SkyrouteProvider) HealthCheck(ctx context.Context) error {
	return nil
}

func (p *SkyrouteProvider) generateMockXMLFlights(req domain.SearchRequest) []SkyrouteOption {
	// Convert to IST timezone
	ist, _ := time.LoadLocation("Asia/Kolkata")
	baseTime := req.DepartDate.In(ist)
	
	return []SkyrouteOption{
		{
			OptionID:       fmt.Sprintf("SR-%d-1", time.Now().Unix()),
			Departure:      req.Origin,
			Arrival:        req.Destination,
			DepartDateTime: baseTime.Add(3*time.Hour + 30*time.Minute).Format(time.RFC3339),
			ArriveDateTime: baseTime.Add(6*time.Hour + 45*time.Minute).Format(time.RFC3339),
			TotalMinutes:   195,
		FareAmount:     5299.00,
		FareCurrency:   "INR",
		OperatingCarrier: "Skyroute Airlines",
		FlightCode:     "SR7001",
		ServiceClass:   "economy",
		Capacity:       42,
		Connections:    0,
	},
	{
		OptionID:       fmt.Sprintf("SR-%d-2", time.Now().Unix()),
		Departure:      req.Origin,
		Arrival:        req.Destination,
		DepartDateTime: baseTime.Add(8 * time.Hour).Format(time.RFC3339),
		ArriveDateTime: baseTime.Add(12*time.Hour + 30*time.Minute).Format(time.RFC3339),
		TotalMinutes:   270,
		FareAmount:     3299.00,
		FareCurrency:   "INR",
		OperatingCarrier: "Skyroute Budget",
		FlightCode:     "SRB205",
		ServiceClass:   "economy",
		Capacity:       70,
		Connections:    2,
	},
	{
		OptionID:       fmt.Sprintf("SR-%d-3", time.Now().Unix()),
		Departure:      req.Origin,
		Arrival:        req.Destination,
		DepartDateTime: baseTime.Add(13 * time.Hour).Format(time.RFC3339),
		ArriveDateTime: baseTime.Add(16*time.Hour + 15*time.Minute).Format(time.RFC3339),
		TotalMinutes:   195,
		FareAmount:     5899.00,
		FareCurrency:   "INR",
		OperatingCarrier: "Skyroute Airlines",
		FlightCode:     "SR7105",
		ServiceClass:   "economy",
		Capacity:       33,
		Connections:    0,
	},
	{
		OptionID:       fmt.Sprintf("SR-%d-4", time.Now().Unix()),
		Departure:      req.Origin,
		Arrival:        req.Destination,
		DepartDateTime: baseTime.Add(17 * time.Hour).Format(time.RFC3339),
		ArriveDateTime: baseTime.Add(20*time.Hour + 10*time.Minute).Format(time.RFC3339),
		TotalMinutes:   190,
		FareAmount:     13999.00,
		FareCurrency:   "INR",
		OperatingCarrier: "Skyroute Premium",
		FlightCode:     "SRP301",
		ServiceClass:   "business",
		Capacity:       16,
		Connections:    0,
	},
	{
		OptionID:       fmt.Sprintf("SR-%d-5", time.Now().Unix()),
		Departure:      req.Origin,
		Arrival:        req.Destination,
		DepartDateTime: baseTime.Add(20 * time.Hour).Format(time.RFC3339),
		ArriveDateTime: baseTime.Add(23 * time.Hour).Format(time.RFC3339),
		TotalMinutes:   180,
		FareAmount:     5499.00,
			FareCurrency:   "INR",
			OperatingCarrier: "Skyroute Airlines",
			FlightCode:     "SR7209",
			ServiceClass:   "economy",
			Capacity:       45,
			Connections:    0,
		},
	}
}

func (p *SkyrouteProvider) convertXMLToFlights(xmlFlights []SkyrouteOption) []domain.Flight {
	flights := make([]domain.Flight, 0, len(xmlFlights))
	ist, _ := time.LoadLocation("Asia/Kolkata")
	
	for _, xf := range xmlFlights {
		departTime, _ := time.Parse(time.RFC3339, xf.DepartDateTime)
		arrivalTime, _ := time.Parse(time.RFC3339, xf.ArriveDateTime)
		// Ensure times are in IST
		departTime = departTime.In(ist)
		arrivalTime = arrivalTime.In(ist)
		
		flights = append(flights, domain.Flight{
			ID:             xf.OptionID,
			Provider:       p.Name(),
			Origin:         xf.Departure,
			Destination:    xf.Arrival,
			DepartTime:     departTime,
			ArrivalTime:    arrivalTime,
			Duration:       xf.TotalMinutes,
			Price:          xf.FareAmount,
			Currency:       xf.FareCurrency,
			Airline:        xf.OperatingCarrier,
			FlightNumber:   xf.FlightCode,
			Class:          xf.ServiceClass,
			AvailableSeats: xf.Capacity,
			Stops:          xf.Connections,
		})
	}
	
	return flights
}
