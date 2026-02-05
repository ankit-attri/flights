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

// CloudwingsProvider is an XML-based mock provider
type CloudwingsProvider struct {
	retryConfig RetryConfig
}

func NewCloudwingsProvider() *CloudwingsProvider {
	return &CloudwingsProvider{
		retryConfig: DefaultRetryConfig(),
	}
}

func (p *CloudwingsProvider) Name() string {
	return "Cloudwings"
}

// XML structures for parsing
type CloudwingsFlightResponse struct {
	XMLName xml.Name           `xml:"FlightResults"`
	Flights []CloudwingsFlight `xml:"Flight"`
}

type CloudwingsFlight struct {
	ID             string  `xml:"FlightID"`
	Origin         string  `xml:"From"`
	Destination    string  `xml:"To"`
	DepartTime     string  `xml:"DepartureDateTime"`
	ArrivalTime    string  `xml:"ArrivalDateTime"`
	Duration       int     `xml:"DurationMinutes"`
	Price          float64 `xml:"Fare"`
	Currency       string  `xml:"Currency"`
	Airline        string  `xml:"CarrierName"`
	FlightNumber   string  `xml:"FlightNo"`
	Class          string  `xml:"CabinClass"`
	AvailableSeats int     `xml:"SeatsAvailable"`
	Stops          int     `xml:"NumberOfStops"`
}

func (p *CloudwingsProvider) Search(ctx context.Context, req domain.SearchRequest) ([]domain.Flight, error) {
	var flights []domain.Flight
	
	err := WithRetry(ctx, p.Name(), p.retryConfig, func() error {
		// Simulate network call
		time.Sleep(time.Duration(70+rand.Intn(100)) * time.Millisecond)
		
		// Simulate occasional failures (10% chance)
		if rand.Float32() < 0.1 {
			return fmt.Errorf("xml parse error")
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

func (p *CloudwingsProvider) HealthCheck(ctx context.Context) error {
	return nil
}

func (p *CloudwingsProvider) generateMockXMLFlights(req domain.SearchRequest) []CloudwingsFlight {
	// Convert to IST timezone
	ist, _ := time.LoadLocation("Asia/Kolkata")
	baseTime := req.DepartDate.In(ist)
	
	return []CloudwingsFlight{
		{
			ID:             fmt.Sprintf("CW-%d-1", time.Now().Unix()),
			Origin:         req.Origin,
			Destination:    req.Destination,
			DepartTime:     baseTime.Add(4 * time.Hour).Format(time.RFC3339),
			ArrivalTime:    baseTime.Add(7 * time.Hour).Format(time.RFC3339),
			Duration:       180,
		Price:          6299.00,
		Currency:       "INR",
		Airline:        "Cloudwings Air",
		FlightNumber:   "CW2001",
		Class:          "Economy",
		AvailableSeats: 38,
		Stops:          0,
	},
	{
		ID:             fmt.Sprintf("CW-%d-2", time.Now().Unix()),
		Origin:         req.Origin,
		Destination:    req.Destination,
		DepartTime:     baseTime.Add(9 * time.Hour).Format(time.RFC3339),
		ArrivalTime:    baseTime.Add(13 * time.Hour).Format(time.RFC3339),
		Duration:       240,
		Price:          3999.00,
		Currency:       "INR",
		Airline:        "Cloudwings Express",
		FlightNumber:   "CWE305",
		Class:          "Economy",
		AvailableSeats: 55,
		Stops:          1,
	},
	{
		ID:             fmt.Sprintf("CW-%d-3", time.Now().Unix()),
		Origin:         req.Origin,
		Destination:    req.Destination,
		DepartTime:     baseTime.Add(11 * time.Hour).Format(time.RFC3339),
		ArrivalTime:    baseTime.Add(14*time.Hour + 15*time.Minute).Format(time.RFC3339),
		Duration:       195,
		Price:          6599.00,
		Currency:       "INR",
		Airline:        "Cloudwings Air",
		FlightNumber:   "CW2107",
		Class:          "Economy",
		AvailableSeats: 20,
		Stops:          0,
	},
	{
		ID:             fmt.Sprintf("CW-%d-4", time.Now().Unix()),
		Origin:         req.Origin,
		Destination:    req.Destination,
		DepartTime:     baseTime.Add(16 * time.Hour).Format(time.RFC3339),
		ArrivalTime:    baseTime.Add(19 * time.Hour).Format(time.RFC3339),
		Duration:       180,
		Price:          16499.00,
			Currency:       "INR",
			Airline:        "Cloudwings Business",
			FlightNumber:   "CWB401",
			Class:          "Business",
			AvailableSeats: 15,
			Stops:          0,
		},
	}
}

func (p *CloudwingsProvider) convertXMLToFlights(xmlFlights []CloudwingsFlight) []domain.Flight {
	flights := make([]domain.Flight, 0, len(xmlFlights))
	ist, _ := time.LoadLocation("Asia/Kolkata")
	
	for _, xf := range xmlFlights {
		departTime, _ := time.Parse(time.RFC3339, xf.DepartTime)
		arrivalTime, _ := time.Parse(time.RFC3339, xf.ArrivalTime)
		// Ensure times are in IST
		departTime = departTime.In(ist)
		arrivalTime = arrivalTime.In(ist)
		
		flights = append(flights, domain.Flight{
			ID:             xf.ID,
			Provider:       p.Name(),
			Origin:         xf.Origin,
			Destination:    xf.Destination,
			DepartTime:     departTime,
			ArrivalTime:    arrivalTime,
			Duration:       xf.Duration,
			Price:          xf.Price,
			Currency:       xf.Currency,
			Airline:        xf.Airline,
			FlightNumber:   xf.FlightNumber,
			Class:          xf.Class,
			AvailableSeats: xf.AvailableSeats,
			Stops:          xf.Stops,
		})
	}
	
	return flights
}
