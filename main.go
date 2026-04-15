package main

import (
	"assignment2/database"
	"assignment2/handler"
	"log"
	"net/http"
	"os"
)

func main() {

	// Handle port assignment (either based on environment variable, or local override)
	port := os.Getenv("PORT")
	if port == "" {
		log.Println("$PORT has not been set. Default: 8080")
		port = "8080"
	}

	// Instantiate new router
	router := http.NewServeMux()

	// Set up and attach handler endpoints to router
	router.HandleFunc(handler.DEFAULT_PATH, handler.EmptyHandler)
	router.HandleFunc(handler.STATUS_PATH, handler.StatusHandler)
	router.HandleFunc(handler.INFO_PATH, handler.InfoHandler)
	router.HandleFunc(handler.EXCHANGE_PATH, handler.ExchangeHandler)
	router.HandleFunc(handler.DASHBOARDS_PATH, handler.DashboardHandler)
	router.HandleFunc(handler.NOTIFICATIONS_PATH, handler.NotificationsHandler)
	router.HandleFunc(handler.REGISTRATION_PATH, handler.RegistrationsHandler)

	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Fatalf("Failed to initialize Firebase client: %v", err)
	}

	// Ensure client is properly closed when application is shut down.
	defer func() {
		if err := client.Close(); err != nil {
			log.Printf("Error closing Firestore client: %v", err)
		}
	}()
	/*
		// Handler instance to inject the Firestore client into.
		handler := &handler.Handler{
			Client: client,
		}
	*/
	// Start server
	log.Println("Starting server on port " + port + " ...")
	log.Fatal(http.ListenAndServe(":"+port, router))

}
