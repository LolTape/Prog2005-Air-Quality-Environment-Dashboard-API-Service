package handler

import (
	"assignment2/database"
	"assignment2/structs"
	"context"
	"encoding/json"
	"errors"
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
	registrationCode := fullPath[len(prefix):]

	registrationCode = strings.ToLower(registrationCode)

	url := "http://129.241.150.113:8080/v3.1/alpha/" + registrationCode


	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Println("failed to initialize firestore client:", err)
		http.Error(w, "database unavailable", http.StatusInternalServerError)
		return
	}
	defer func() {
		if err := client.Close(); err != nil {
			log.Println("failed closing firestore client:", err)
		}
	}()



 	// Gets the registration
	registration, err := getRegistration(r.Context(), client, registrationCode)
	if err != nil {
		if errors.Is(err, firestore.ErrNotFound) {
			http.Error(w, "registration not found", http.StatusNotFound)
			return
		}
		log.Println("failed retrieving registration:", err)
		http.Error(w, "failed to retrieve registration", http.StatusInternalServerError)
		return
	}


	// calls to build the dashboard
	dashboard, err := buildDashboard(r.Context(), registration)
	if err != nil {
		log.Println("failed building dashboard:", err)
		http.Error(w, "failed to build dashboard", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(dashboard)
}


func buildDashboard(ctx context.Context, registration *structs.Registration) (*structs.DashboardResponse, error) {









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
