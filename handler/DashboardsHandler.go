package handler

import (
	"assignment2/database"
	"assignment2/internal"
	"assignment2/structs"
	"assignment2/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
	"cloud.google.com/go/firestore"
)

var OpenAQAPIKey = os.Getenv("OPENAQ_API_KEY")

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
	id := fullPath[len(prefix):]

	id = strings.ToLower(id)

	// Get registration from Firebase
	reg, err := handler.GetRegistration(id)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"configuration not found: %s"}`, err.Error()), http.StatusNotFound)
		return
	}

	// Build dashboard response and return even if fail halfway
	dashboard, err := buildDashboard(reg)
	if err != nil {
		log.Println("failed to build dashboard: ", err)
	}



	// Send response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(dashboard)
}


















// writeJSONError writes a JSON formatted error response.
func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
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
