package api

import (
	"flights/internal/aggregator"
	"time"

	"github.com/gin-gonic/gin"
)

// SetupRouter configures and returns the Gin router
func SetupRouter(agg *aggregator.FlightAggregator) *gin.Engine {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)
	
	router := gin.New()
	
	// Middleware
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(corsMiddleware())
	
	// Create handler
	flightHandler := NewFlightHandler(agg)
	
	// Routes
	v1 := router.Group("/api/v1")
	{
		flights := v1.Group("/flights")
		{
			flights.GET("/search", flightHandler.SearchFlights)
		}
		
		v1.GET("/health", flightHandler.HealthCheck)
	}
	
	// Root endpoint
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"service": "Flight Search API",
			"version": "1.0.0",
			"endpoints": gin.H{
				"search": "/api/v1/flights/search",
				"health": "/api/v1/health",
			},
		})
	})
	
	return router
}

// corsMiddleware handles CORS
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	}
}

// requestLoggerMiddleware logs request details
func requestLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		
		c.Next()
		
		duration := time.Since(start)
		c.Writer.Header().Set("X-Response-Time", duration.String())
	}
}
