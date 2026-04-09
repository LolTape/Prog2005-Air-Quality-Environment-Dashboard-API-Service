package main

import (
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
	router.HandleFunc(handler.SET_REG_PATH, handler.NewRegistration)
	/*
		client, err := database.GetFirebaseClient()
		if err != nil {
			return
		}

		ctx := database.GetFirebaseContext()
		users := client.Auth.Users(ctx, "")
		for {
			user, err := users.Next()

			if errors.Is(err, iterator.Done) {
				break
			}

			if err != nil {
				log.Printf("Error in user fetch %v\n", err)
				log.Println("Firebase Auth might not be enabled in the console. Continuing...")
				break
			}
			log.Print(user)
		}
	*/
	// Start server
	log.Println("Starting server on port " + port + " ...")
	log.Fatal(http.ListenAndServe(":"+port, router))

}
