package main

import (
	"assignment2/database"
	"assignment2/handler"
	"assignment2/middleware"
	"log"
	"net/http"
	"os"
)

func main() {
	// Handle port assignment
	port := os.Getenv("PORT")
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	// Initialize Firebase client once at startup
	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Fatalf("Failed to initialize Firebase client: %v", err)
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Printf("Error closing Firestore client: %v", err)
		}
	}()

	// Instantiate router and attach handlers
	router := http.NewServeMux()
	router.HandleFunc(handler.DEFAULT_PATH, handler.EmptyHandler)
	router.HandleFunc(handler.STATUS_PATH, handler.StatusHandler)
	router.HandleFunc(handler.INFO_PATH, handler.InfoHandler)
	router.HandleFunc(handler.EXCHANGE_PATH, handler.ExchangeHandler)
	router.HandleFunc(handler.DASHBOARDS_PATH, handler.DashboardHandler)
	router.HandleFunc(handler.NOTIFICATIONS_PATH, handler.NotificationsHandler)
	router.HandleFunc(handler.REGISTRATION_PATH, handler.RegistrationsHandler)
	router.HandleFunc(handler.AUTH_PATH, handler.AuthenticationHandler)

	// Wrap router with auth middleware
	wrappedRouter := middleware.AuthMiddleware(router)

	// Start server – this blocks, so nothing after this line runs
	log.Println("Starting server on port " + port + " ...")
	log.Fatal(http.ListenAndServe(":"+port, wrappedRouter))
}
