package aggregator

import (
	"context"
	"flights/internal/domain"
	"flights/internal/providers"
	"log"
	"sort"
	"sync"
	"time"
)

// FlightAggregator manages concurrent searches across multiple providers
type FlightAggregator struct {
	providers []providers.Provider
	timeout   time.Duration
}

// NewFlightAggregator creates a new aggregator with the given providers
func NewFlightAggregator(providerList []providers.Provider, timeout time.Duration) *FlightAggregator {
	return &FlightAggregator{
		providers: providerList,
		timeout:   timeout,
	}
}

// ProviderResult holds the result from a single provider
type ProviderResult struct {
	Provider string
	Flights  []domain.Flight
	Error    error
	Duration time.Duration
}

// AggregatedResult holds the combined results from all providers
type AggregatedResult struct {
	Flights        []domain.Flight
	ProviderErrors []domain.ProviderError
	TotalProviders int
	SuccessCount   int
	FailureCount   int
	TotalDuration  time.Duration
}

// Search performs concurrent searches across all providers
func (a *FlightAggregator) Search(ctx context.Context, req domain.SearchRequest) (*AggregatedResult, error) {
	startTime := time.Now()
	
	// Create context with timeout
	searchCtx, cancel := context.WithTimeout(ctx, a.timeout)
	defer cancel()
	
	// Channel to collect results from all providers
	resultsChan := make(chan ProviderResult, len(a.providers))
	
	// WaitGroup to wait for all goroutines
	var wg sync.WaitGroup
	
	log.Printf("[Aggregator] Starting concurrent search across %d providers", len(a.providers))
	
	// Launch goroutine for each provider
	for _, provider := range a.providers {
		wg.Add(1)
		go a.searchProvider(searchCtx, provider, req, resultsChan, &wg)
	}
	
	// Close results channel after all goroutines complete
	go func() {
		wg.Wait()
		close(resultsChan)
	}()
	
	// Collect and aggregate results
	result := &AggregatedResult{
		Flights:        make([]domain.Flight, 0),
		ProviderErrors: make([]domain.ProviderError, 0),
		TotalProviders: len(a.providers),
	}
	
	for providerResult := range resultsChan {
		if providerResult.Error != nil {
			log.Printf("[Aggregator] Provider %s failed: %v (took %v)", 
				providerResult.Provider, providerResult.Error, providerResult.Duration)
			result.ProviderErrors = append(result.ProviderErrors, domain.ProviderError{
				Provider: providerResult.Provider,
				Error:    providerResult.Error,
			})
			result.FailureCount++
		} else {
			log.Printf("[Aggregator] Provider %s succeeded: %d flights (took %v)", 
				providerResult.Provider, len(providerResult.Flights), providerResult.Duration)
			result.Flights = append(result.Flights, providerResult.Flights...)
			result.SuccessCount++
		}
	}
	
	result.TotalDuration = time.Since(startTime)
	
	log.Printf("[Aggregator] Search completed: %d flights from %d/%d providers (took %v)", 
		len(result.Flights), result.SuccessCount, result.TotalProviders, result.TotalDuration)
	
	return result, nil
}

// searchProvider performs search for a single provider
func (a *FlightAggregator) searchProvider(
	ctx context.Context,
	provider providers.Provider,
	req domain.SearchRequest,
	resultsChan chan<- ProviderResult,
	wg *sync.WaitGroup,
) {
	defer wg.Done()
	
	startTime := time.Now()
	
	flights, err := provider.Search(ctx, req)
	
	resultsChan <- ProviderResult{
		Provider: provider.Name(),
		Flights:  flights,
		Error:    err,
		Duration: time.Since(startTime),
	}
}

// SortBy represents the field to sort by
type SortBy string

const (
	SortByPrice         SortBy = "price"
	SortByDuration      SortBy = "duration"
	SortByDepartureTime SortBy = "departure_time"
	SortByArrivalTime   SortBy = "arrival_time"
	SortByStops         SortBy = "stops"
)

// SortOrder represents the sort order
type SortOrder string

const (
	SortOrderAsc  SortOrder = "asc"
	SortOrderDesc SortOrder = "desc"
)

// SortFlights sorts flights by the specified field and order
func SortFlights(flights []domain.Flight, sortBy SortBy, sortOrder SortOrder) {
	if len(flights) == 0 {
		return
	}

	sort.Slice(flights, func(i, j int) bool {
		var less bool

		switch sortBy {
		case SortByPrice:
			less = flights[i].Price < flights[j].Price
		case SortByDuration:
			less = flights[i].Duration < flights[j].Duration
		case SortByDepartureTime:
			less = flights[i].DepartTime.Before(flights[j].DepartTime)
		case SortByArrivalTime:
			less = flights[i].ArrivalTime.Before(flights[j].ArrivalTime)
		case SortByStops:
			less = flights[i].Stops < flights[j].Stops
		default:
			// Default to price if invalid sortBy
			less = flights[i].Price < flights[j].Price
		}

		if sortOrder == SortOrderDesc {
			return !less
		}
		return less
	})
}

// Paginate applies pagination to the flight results
func Paginate(flights []domain.Flight, page, pageSize int) domain.SearchResponse {
	totalCount := len(flights)
	totalPages := (totalCount + pageSize - 1) / pageSize
	
	if page < 1 {
		page = 1
	}
	
	if page > totalPages && totalPages > 0 {
		page = totalPages
	}
	
	start := (page - 1) * pageSize
	end := start + pageSize
	
	if start > totalCount {
		start = totalCount
	}
	
	if end > totalCount {
		end = totalCount
	}
	
	paginatedFlights := flights[start:end]
	
	return domain.SearchResponse{
		Flights:    paginatedFlights,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}
}
