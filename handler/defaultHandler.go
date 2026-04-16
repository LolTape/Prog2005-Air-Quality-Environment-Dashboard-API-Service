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
	output += "/envdash/v1/status \n"
	output += "/envdash/v1/registrations \n"
	output += "/envdash/v1/registrations/{id} \n"
	output += "/envdash/v1/dashboards{id} \n"
	output += "/envdash/v1/notifications \n"
	output += "/envdash/v1/notifications/{id} \n"

	_, err := fmt.Fprintf(w, "%v", output)
	if err != nil {
		http.Error(w, "Error when returning output", http.StatusInternalServerError)
		log.Println("Error when returning output EmptyHandler, ", err, http.StatusInternalServerError)
	}
}
