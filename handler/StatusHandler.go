package handler

import (
	"assignment_1/structs"
	"assignment_1/utils"
	"encoding/json"
	"log"
	"net/http"
	"os"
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

	//Status test URLs
	restCountriesURL := "http://129.241.150.113:8080/v3.1/alpha/NO"
	currenciesURL := "http://129.241.150.113:9090/currency/NOR"
	MeteoURL := "https://api.open-meteo.com/v1/forecast?latitude=60.79803&longitude=10.68509&daily=temperature_2m_mean"
	OpenaqURl := "https://api.openaq.org/v3/locations/8118"
	NominatimURL := "https://nominatim.openstreetmap.org/status"

	//Get status function
	getStatus := func(url string) int {
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			log.Println("Error creating request:", err)
			return 0
		}

		// Adding api keys to request header for those who need it
		if url == OpenaqURl {
			req.Header.Set("X-API-Key", os.Getenv("OPENAQ_API_KEY"))
		}

		client := &http.Client{}
		resp, err := client.Do(req)

		// Error handling fetching error
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			log.Println("Error fetching status:", err)
			return 0
		}
		defer resp.Body.Close()

		// Returns response status code
		return resp.StatusCode
	}

	//Populate response struct
	status := structs.StatusResponse{
		RestCountriesAPI: getStatus(restCountriesURL),
		CurrenciesAPI:    getStatus(currenciesURL),
		MeteoAPI:         getStatus(MeteoURL),
		OpenaqAPI:        getStatus(OpenaqURl),
		NominatimAPI:     getStatus(NominatimURL),
		//NotificationDB:   , //To be added later
		//WebHooks:         , //To be added later
		Version: "v1",
		Uptime:  utils.UpTime(),
	}

	// Encoding  Json response
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	err := encoder.Encode(status)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error encoding status handleGetRequestStatus, ", err, http.StatusInternalServerError)
		return
	}

}
