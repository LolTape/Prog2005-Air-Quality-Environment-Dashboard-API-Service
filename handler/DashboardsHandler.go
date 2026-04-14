package handler

import (
	"net/http"
	"strings"
	"time"
)

func DashboardHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {
	case http.MethodGet:
		handleGetdashboardRequest(w, r)
	default:
		http.Error(w, "REST Method '"+r.Method+"' not supported. Currently only '"+http.MethodGet+
			"' and '"+http.MethodPost+"' are supported.", http.StatusNotImplemented)
		return
	}

}

func handleGetdashboardRequest(w http.ResponseWriter, r *http.Request) {
	fullPath := r.URL.Path
	prefix := "/envdash/v1/dashboards/"
	registrationCode := fullPath[len(prefix):]

	registrationCode = strings.ToLower(registrationCode)

	url := "http://129.241.150.113:8080/v3.1/alpha/" + registrationCode
	client := &http.Client{Timeout: 5 * time.Second}

	if registrationCode == r.URL.Path { // If the path is invalid
		http.Error(w, "Invalid path", http.StatusBadRequest)
		return
	}

	{
		"country": "Norway",
		"isoCode": "NO",
		"features": {
		"temperature": -1.2,
			"precipitation": 0.80,
			"airQuality": {
			"pm25": 8.4,
				"pm10": 14.2,
				"level": "Good"
		},
		"capital": "Oslo",
			"coordinates": {
			"latitude": 62.0,
				"longitude": 10.0
		},
		"population": 5379475,
			"area": 323802.0,
			"targetCurrencies": {
			"EUR": 0.087701,
				"USD": 0.095184,
				"SEK": 0.978272
		}
	},
		"lastRetrieval": "20250301 18:15"
	}


}
