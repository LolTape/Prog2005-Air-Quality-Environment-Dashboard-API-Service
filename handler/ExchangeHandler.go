package handler

import (
	"assignment_1/structs"
	"assignment_1/utils"
	"encoding/json"
	"log"
	"net/http"
)

// ExchangeHandler returns error or calls handleGetRequestExchange if Get method is used
// Parameters:
//
//	w: an http.ResponseWriter to report HTTP errors back to the client
//	r: a http.Request containing information about the client request
func ExchangeHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		handleGetRequestExchange(w, r)
	default:
		http.Error(w, "REST Method '"+r.Method+"' not supported. Currently only '"+http.MethodGet+
			"' and '"+http.MethodPost+"' are supported.", http.StatusNotImplemented)
		return
	}
}

// handleGetRequestExchange handles requests for a countries bordering exchange rates
//
// Validates the country code. Retrieves country information from an external API
// Extracts the base currency of the country. Retrieves the currencies of bordering countries
// Fetches exchange rates for the base currency. Filters the exchange rates to only have bordering countries
// Returns a response containing the correct information
// Parameters:
//
//	w: an http.ResponseWriter to report HTTP errors back to the client
//	r: a http.Request containing information about the client request
func handleGetRequestExchange(w http.ResponseWriter, r *http.Request) {

	fullPath := r.URL.Path
	prefix := "/countryinfo/v1/exchange/"
	countryCode := fullPath[len(prefix):]

	if len(countryCode) != 2 {
		http.Error(w, "Invalid country code", http.StatusBadRequest)
		return
	}

	//	fmt.Println(countryCode)

	url := "http://129.241.150.113:8080/v3.1/alpha/" + countryCode + "?fields=name,borders,currencies,cca3"
	resp, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error trying to create GET request handleGetRequestExchange, ", err, http.StatusInternalServerError)
		return
	}
	//Connects to a client to be used for decoding
	c := http.Client{}
	// Close the reader of the body properly
	defer c.CloseIdleConnections()
	resp_client, err := c.Do(resp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error during request execution handleGetRequestExchange: ", err, http.StatusInternalServerError)
		return
	}
	// Decodes json body sent from the API
	decoder := json.NewDecoder(resp_client.Body)
	Exchange := structs.Exchange{}

	err = decoder.Decode(&Exchange)
	if err != nil {
		log.Println("Error during json decoding on handleGetRequestExchange: ", err)
		return
	}

	baseCurrency := utils.ExtractBaseCurrency(Exchange)

	//fmt.Println(baseCurrency)
	//loop that builds a list with all the border currencies
	currencies := []string{}
	for _, border := range Exchange.Borders {
		currency := getBorderCurrencies(w, border)
		currencies = append(currencies, currency)
	}

	ExchangeRates := getExchange(w, baseCurrency)
	FilteredExchangeRates := make(map[string]float64)
	//loop that extracts the matches the correct currencies
	for _, curr := range currencies {
		if rate, exists := ExchangeRates[curr]; exists {
			FilteredExchangeRates[curr] = rate
		}
	}

	ExchangeResponse := structs.ExchangeResponse{
		Country:       Exchange.Country.Name,
		BaseCurrency:  baseCurrency,
		ExchangeRates: FilteredExchangeRates,
	}

	//finalOutput
	w.Header().Set("Content-Type", "application/json")
	encoder := json.NewEncoder(w)
	err2 := encoder.Encode(ExchangeResponse)
	if err2 != nil {
		http.Error(w, err2.Error(), http.StatusInternalServerError)
		return
	}
}

// getExchange retrieves exchange rates for given base currency
// Parameters:
//
//	w: an http.ResponseWriter to report HTTP errors back to the client
//	baseCurrency: a string representing the base currency code ex: "NOK"
func getExchange(w http.ResponseWriter, baseCurrency string) map[string]float64 {

	url := "http://129.241.150.113:9090/currency/" + baseCurrency
	resp, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error trying to create GET request on getExchange, ", err, http.StatusInternalServerError)
		return nil
	}
	//	fmt.Printf("rawdata:\n%v", resp)

	c := http.Client{}
	defer c.CloseIdleConnections()
	resp_client, err := c.Do(resp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error during request execution getExchange: ", err, http.StatusInternalServerError)
		return nil
	}

	decoder := json.NewDecoder(resp_client.Body)
	ExchangeRates := structs.ExchangeRates{}

	err = decoder.Decode(&ExchangeRates)
	if err != nil {
		log.Println("Error during json decoding on getExchange: ", err)
		return nil
	}

	//	fmt.Printf("Exchanges:\n%v", ExchangeRates)

	return ExchangeRates.Rates
}

// getBorderCurrencies retrieves the base currency code of a bordering country
// Parameters:
//
//	w: an http.ResponseWriter to report HTTP errors back to the client
//	borderCountry: a string representing the country code
func getBorderCurrencies(w http.ResponseWriter, borderCountry string) string {

	url := "http://129.241.150.113:8080/v3.1/alpha/" + borderCountry + "?fields=currencies"
	resp, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error trying to create GET request getBorderCurrencies, ", err, http.StatusInternalServerError)
		return ""
	}

	c := http.Client{}
	defer c.CloseIdleConnections()
	resp_client, err := c.Do(resp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		log.Println("Error during request execution getBorderCurrencies: ", err, http.StatusInternalServerError)
		return ""
	}

	decoder := json.NewDecoder(resp_client.Body)
	intake := structs.Exchange{}

	err = decoder.Decode(&intake)
	if err != nil {
		log.Println("Error during json decoding getBorderCurrencies: ", err)
		return ""
	}

	baseCurrency := utils.ExtractBaseCurrency(intake)
	return baseCurrency

}
