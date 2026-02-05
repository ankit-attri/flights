package domain

import "time"

// SearchRequest represents the flight search parameters
type SearchRequest struct {
	Origin      string     `json:"origin" binding:"required"`
	Destination string     `json:"destination" binding:"required"`
	DepartDate  time.Time  `json:"depart_date" binding:"required"`
	ReturnDate  *time.Time `json:"return_date,omitempty"`
	Passengers  int        `json:"passengers" binding:"required,min=1"`
	Class       string     `json:"class,omitempty"` // economy, business, first
}

// Flight represents a single flight option
type Flight struct {
	ID             string    `json:"id"`
	Provider       string    `json:"provider"`
	Origin         string    `json:"origin"`
	Destination    string    `json:"destination"`
	DepartTime     time.Time `json:"depart_time"`
	ArrivalTime    time.Time `json:"arrival_time"`
	Duration       int       `json:"duration_minutes"`
	Price          float64   `json:"price"`
	Currency       string    `json:"currency"`
	Airline        string    `json:"airline"`
	FlightNumber   string    `json:"flight_number"`
	Class          string    `json:"class"`
	AvailableSeats int       `json:"available_seats"`
	Stops          int       `json:"stops"`
}

// SearchResponse represents the paginated response
type SearchResponse struct {
	Flights    []Flight `json:"flights"`
	TotalCount int      `json:"total_count"`
	Page       int      `json:"page"`
	PageSize   int      `json:"page_size"`
	TotalPages int      `json:"total_pages"`
}

// ProviderError represents an error from a provider
type ProviderError struct {
	Provider string
	Error    error
}
