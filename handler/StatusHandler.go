package handler

import (
	"assignment_1/structs"
	"assignment_1/utils"
	"encoding/json"
	"log"
	"net/http"
)

// StatusHandler returns error or calls handleGetRequestStatus if Get method is used
// Parameters:
//
//	w: an http.ResponseWriter to report HTTP errors back to the client
//	r: a http.Request containing information about the client request
func StatusHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		handleGetRequestSatus(w, r)
	default:
		http.Error(w, "REST Method '"+r.Method+"' not supported. Currently only '"+http.MethodGet+
			"' and '"+http.MethodPost+"' are supported.", http.StatusNotImplemented)
		return
	}
}

// handleGetRequestStatus checks the status of external APIs and reports them
//
// Uses a helper function to perform GET requests and return HTTP status codes
// Constructs a StatusResponse containing API statuses, service version, and uptime
// Sends the proper result
//
// Parameters:
//
//	w: http.ResponseWriter to send JSON response or errors
//	r: http.Request containing client request information
func handleGetRequestSatus(w http.ResponseWriter, r *http.Request) {

	restCountriesURL := "http://129.241.150.113:8080/v3.1/alpha/NO"
	currenciesURL := "http://129.241.150.113:9090/currency/NOR"

	getStatus := func(url string) int {
		resp, err := http.Get(url)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			log.Println("Error fetching status handleGetRequestStatus, ", err, http.StatusInternalServerError)
			return 0
		}
		defer resp.Body.Close()
		return resp.StatusCode //returns received status
	}

	status := structs.StatusResponse{
		RestCountriesAPI: getStatus(restCountriesURL),
		CurrenciesAPI:    getStatus(currenciesURL),
		Version:          "v1",
		Uptime:           utils.UpTime(),
	}

	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	err := encoder.Encode(status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error encoding status handleGetRequestStatus, ", err, http.StatusInternalServerError)
		return
	}

}
