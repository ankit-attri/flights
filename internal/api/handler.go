package api

import (
	"flights/internal/aggregator"
	"flights/internal/domain"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// FlightHandler handles flight search requests
type FlightHandler struct {
	aggregator *aggregator.FlightAggregator
}

// NewFlightHandler creates a new flight handler
func NewFlightHandler(agg *aggregator.FlightAggregator) *FlightHandler {
	return &FlightHandler{
		aggregator: agg,
	}
}

// SearchFlights handles the flight search endpoint
// @Summary Search for flights
// @Description Search flights across multiple providers
// @Tags flights
// @Accept json
// @Produce json
// @Param origin query string true "Origin airport code"
// @Param destination query string true "Destination airport code"
// @Param depart_date query string true "Departure date (YYYY-MM-DD)"
// @Param return_date query string false "Return date (YYYY-MM-DD)"
// @Param passengers query int true "Number of passengers"
// @Param class query string false "Cabin class (economy, business, first)"
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Page size (default: 10)"
// @Param sort_by query string false "Sort field (price, duration, departure_time, arrival_time, stops) (default: price)"
// @Param sort_order query string false "Sort order (asc, desc) (default: asc)"
// @Success 200 {object} domain.SearchResponse
// @Router /api/v1/flights/search [get]
func (h *FlightHandler) SearchFlights(c *gin.Context) {
	log.Printf("[Handler] Received search request from %s", c.ClientIP())
	
	// Parse query parameters
	origin := c.Query("origin")
	destination := c.Query("destination")
	departDateStr := c.Query("depart_date")
	returnDateStr := c.Query("return_date")
	passengersStr := c.DefaultQuery("passengers", "1")
	class := c.DefaultQuery("class", "economy")
	pageStr := c.DefaultQuery("page", "1")
	pageSizeStr := c.DefaultQuery("page_size", "10")
	
	// Validate required fields
	if origin == "" || destination == "" || departDateStr == "" {
		log.Printf("[Handler] Validation failed: missing required fields")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "origin, destination, and depart_date are required",
		})
		return
	}
	
	// Parse departure date
	departDate, err := time.Parse("2006-01-02", departDateStr)
	if err != nil {
		log.Printf("[Handler] Invalid depart_date format: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid depart_date format, use YYYY-MM-DD",
		})
		return
	}
	
	// Parse return date if provided
	var returnDate *time.Time
	if returnDateStr != "" {
		rd, err := time.Parse("2006-01-02", returnDateStr)
		if err != nil {
			log.Printf("[Handler] Invalid return_date format: %v", err)
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid return_date format, use YYYY-MM-DD",
			})
			return
		}
		returnDate = &rd
	}
	
	// Parse passengers
	passengers, err := strconv.Atoi(passengersStr)
	if err != nil || passengers < 1 {
		log.Printf("[Handler] Invalid passengers value: %s", passengersStr)
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "passengers must be a positive integer",
		})
		return
	}
	
	// Parse pagination
	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}
	
	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil || pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}
	
	// Parse sorting parameters
	sortByStr := c.DefaultQuery("sort_by", "price")
	sortOrderStr := c.DefaultQuery("sort_order", "asc")
	
	// Validate and convert sort parameters
	sortBy := aggregator.SortBy(sortByStr)
	validSortFields := map[string]bool{
		"price":          true,
		"duration":       true,
		"departure_time": true,
		"arrival_time":   true,
		"stops":          true,
	}
	if !validSortFields[string(sortBy)] {
		sortBy = aggregator.SortByPrice // Default to price
		log.Printf("[Handler] Invalid sort_by value '%s', defaulting to 'price'", sortByStr)
	}
	
	sortOrder := aggregator.SortOrder(sortOrderStr)
	if sortOrder != aggregator.SortOrderAsc && sortOrder != aggregator.SortOrderDesc {
		sortOrder = aggregator.SortOrderAsc // Default to ascending
		log.Printf("[Handler] Invalid sort_order value '%s', defaulting to 'asc'", sortOrderStr)
	}
	
	// Create search request
	searchReq := domain.SearchRequest{
		Origin:      origin,
		Destination: destination,
		DepartDate:  departDate,
		ReturnDate:  returnDate,
		Passengers:  passengers,
		Class:       class,
	}
	
	log.Printf("[Handler] Searching: %s -> %s on %s (%d passengers, %s class)",
		origin, destination, departDate.Format("2006-01-02"), passengers, class)
	
	// Perform aggregated search
	result, err := h.aggregator.Search(c.Request.Context(), searchReq)
	if err != nil {
		log.Printf("[Handler] Search failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "search failed",
		})
		return
	}
	
	// Log provider failures (if any)
	if len(result.ProviderErrors) > 0 {
		log.Printf("[Handler] %d provider(s) failed", len(result.ProviderErrors))
		for _, pe := range result.ProviderErrors {
			log.Printf("[Handler] Provider %s error: %v", pe.Provider, pe.Error)
		}
	}
	
	// Apply sorting
	aggregator.SortFlights(result.Flights, sortBy, sortOrder)
	log.Printf("[Handler] Sorted flights by %s (%s)", sortBy, sortOrder)
	
	// Apply pagination
	paginatedResponse := aggregator.Paginate(result.Flights, page, pageSize)
	
	log.Printf("[Handler] Returning %d flights (page %d/%d) from %d total",
		len(paginatedResponse.Flights), page, paginatedResponse.TotalPages, paginatedResponse.TotalCount)
	
	// Add metadata to response
	c.Header("X-Total-Providers", strconv.Itoa(result.TotalProviders))
	c.Header("X-Success-Providers", strconv.Itoa(result.SuccessCount))
	c.Header("X-Failed-Providers", strconv.Itoa(result.FailureCount))
	c.Header("X-Search-Duration", result.TotalDuration.String())
	
	c.JSON(http.StatusOK, paginatedResponse)
}

// HealthCheck handles the health check endpoint
func (h *FlightHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}
