package main

import (
	"context"
	"flights/config"
	"flights/internal/aggregator"
	"flights/internal/api"
	"flights/internal/providers"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	log.Println("Starting Flight Search API...")
	
	// Load configuration
	cfg := config.LoadConfig()
	log.Printf("Configuration loaded: Port=%s, Timeout=%v", cfg.Server.Port, cfg.Providers.SearchTimeout)
	
	// Initialize providers
	providerList := initializeProviders()
	log.Printf("Initialized %d providers", len(providerList))
	
	// Create aggregator
	agg := aggregator.NewFlightAggregator(providerList, cfg.Providers.SearchTimeout)
	log.Println("Flight aggregator created")
	
	// Setup router
	router := api.SetupRouter(agg)
	log.Println("Router configured")
	
	// Create HTTP server
	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}
	
	// Start server in goroutine
	go func() {
		log.Printf("Server starting on port %s", cfg.Server.Port)
		log.Printf("API endpoint: http://localhost:%s/api/v1/flights/search", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()
	
	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	
	log.Println("Shutting down server...")
	
	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()
	
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}
	
	log.Println("Server stopped")
}

// initializeProviders creates and returns all flight providers
func initializeProviders() []providers.Provider {
	return []providers.Provider{
		// JSON-based providers
		providers.NewSkywayProvider(),
		providers.NewJetstreamProvider(),
		providers.NewAirglideProvider(),
		
		// XML-based providers
		providers.NewCloudwingsProvider(),
		providers.NewSkyrouteProvider(),
	}
}