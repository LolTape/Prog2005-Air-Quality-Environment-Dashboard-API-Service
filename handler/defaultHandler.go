package handler

import (
	"fmt"
	"log"
	"net/http"
)

// EmptyHandler handles requests to unsupported paths
// Returns a 404 response with information about available service endpoints.
// Sends an explanation of the correct usage and paths
// Parameters:
//
//	w: http.ResponseWriter used to send the response to the client.
func EmptyHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusNotFound)

	output := "This service does not provide any functionality on root path level. Please use a valid path.\n"
	output += "/countryinfo/v1/status \n"
	output += "/countryinfo/v1/info/{two-word-letter-country-code}\n"
	output += "/countryinfo/v1/exchange/{two-word-letter-country-code}\n"

	_, err := fmt.Fprintf(w, "%v", output)
	if err != nil {
		http.Error(w, "Error when returning output", http.StatusInternalServerError)
		log.Println("Error when returning output EmptyHandler, ", err, http.StatusInternalServerError)
	}
}
