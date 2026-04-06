package main

import (
	"fmt"
	"net/http"
	"os"

	"campusconnect/go-service/handlers"
	"campusconnect/go-service/middleware"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	
	// Ensure API_KEY is set for test cases
	if os.Getenv("API_KEY") == "" {
		os.Setenv("API_KEY", "test-api-key-change-me")
	}

	analyticsHandler := &handlers.AnalyticsHandler{DB: nil} // No real db needed since mocked
	webhookHandler := &handlers.WebhookHandler{}

	mux := http.NewServeMux()

	// Protected routes
	mux.HandleFunc("/api/v1/analytics/popular", middleware.APIKeyAuth(analyticsHandler.PopularEvents))
	mux.HandleFunc("/api/v1/analytics/categories", middleware.APIKeyAuth(analyticsHandler.Categories))
	mux.HandleFunc("/api/v1/analytics/weekly", middleware.APIKeyAuth(analyticsHandler.Weekly))
	mux.HandleFunc("/api/v1/notifications", middleware.APIKeyAuth(analyticsHandler.Notifications))

	// Webhook route
	mux.HandleFunc("/api/v1/webhooks/events", middleware.APIKeyAuth(webhookHandler.HandleEvent))

	fmt.Printf("Starting Go service on :%s\n", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		fmt.Printf("Server failed: %v\n", err)
	}
}
