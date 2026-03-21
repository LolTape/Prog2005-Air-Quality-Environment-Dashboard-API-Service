package handler

import (
	"assignment_1/structs"
	"encoding/json"
	"log"
	"net/http"
)

// InfoHandler returns error or calls handleGetRequest if Get method is used
// Parameters:
//
//	w: an http.ResponseWriter to report HTTP errors back to the client
//	r: a http.Request containing information about the client request
func InfoHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		handleGetRequest(w, r)
	default:
		http.Error(w, "REST Method '"+r.Method+"' not supported. Currently only '"+http.MethodGet+
			"' and '"+http.MethodPost+"' are supported.", http.StatusNotImplemented)
		return
	}

}

// handleGetRequest processes a request to retrieve narrowed information about a specific country
//
// Extracts and validates a 2-character country code from the URL. Requests country data from an external API
// Prepares and sends a response
// Parameters:
//
//	w: an http.ResponseWriter to report HTTP errors back to the client
//	r: a http.Request containing information about the client request
func handleGetRequest(w http.ResponseWriter, r *http.Request) {
	fullPath := r.URL.Path
	prefix := "/countryinfo/v1/info/"
	countryCode := fullPath[len(prefix):]

	if len(countryCode) != 2 {
		http.Error(w, "Invalid country code", http.StatusBadRequest)
		return
	}

	//	fmt.Println(countryCode)

	url := "http://129.241.150.113:8080/v3.1/alpha/" + countryCode + "?fields=name,continents,population,area,languages,borders,flags,capital"
	resp, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error trying to create GET request handleGetRequest, ", err, http.StatusInternalServerError)
		return
	}

	c := http.Client{}
	defer c.CloseIdleConnections()
	resp_client, err := c.Do(resp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error during request execution handleGetRequest: ", err, http.StatusInternalServerError)
		return
	}

	decoder := json.NewDecoder(resp_client.Body)
	infoResp := structs.InfoResponse{}

	err = decoder.Decode(&infoResp)
	if err != nil {
		log.Println("Error during json decoding handleGetRequest: ", err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	err2 := encoder.Encode(infoResp)
	if err2 != nil {
		http.Error(w, err2.Error(), http.StatusInternalServerError)
		return
	}

}
