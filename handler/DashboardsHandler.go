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




// buildDashboard populates a DashboardResponse from a Registration and live external data.
func buildDashboard(reg *structs.Registration) (*structs.DashboardResponse, error) {
	// Fetch basic country data (needed for coordinates, capital, population, area, currencies)
	countryData, err := fetchCountryData(reg.IsoCode)
	if err != nil {
		log.Printf("warning: could not fetch country data for %s: %v", reg.IsoCode, err)
		// Continue with partial data
	}


	resp := &structs.DashboardResponse{
		Country:       reg.Country,
		ISOCode:       reg.IsoCode,
		LastRetrieval: time.Now().Format("20060102 15:04"),
		Features:      structs.DashboardFeatures{},
	}

	// Helper to safely dereference country data fields
	var lat, lng float64
	var capital string
	var population int64
	var area float64
	var baseCurrency string
	if countryData != nil {
		lat = countryData.LatLng[0]
		lng = countryData.LatLng[1]
		if len(countryData.Capital) > 0 {
			capital = countryData.Capital[0]
		}
		population = countryData.Population
		area = countryData.Area
		// Extract first currency code as base currency
		for code := range countryData.Currencies {
			baseCurrency = code
			break
		}
	}

	// 1. Capital
	if reg.Features.Capital {
		if capital != "" {
			resp.Features.Capital = &capital
		}
	}

	// 2. Coordinates
	if reg.Features.Coordinates && countryData != nil && len(countryData.LatLng) == 2 {
		resp.Features.Coordinates = &structs.Coordinates{
			Latitude:  lat,
			Longitude: lng,
		}
	}

	// 3. Population
	if reg.Features.Population && population > 0 {
		resp.Features.Population = &population
	}

	// 4. Area
	if reg.Features.Area && area > 0 {
		resp.Features.Area = &area
	}

	// 5. Temperature & Precipitation (from Open-Meteo)
	if reg.Features.Temperature || reg.Features.Precipitation {
		if countryData != nil && len(countryData.LatLng) == 2 {
			weather, err := fetchWeather(lat, lng)
			if err == nil {
				if reg.Features.Temperature && weather.TemperatureMean != nil {
					resp.Features.Temperature = weather.TemperatureMean
				}
				if reg.Features.Precipitation && weather.PrecipitationMean != nil {
					resp.Features.Precipitation = weather.PrecipitationMean
				}
			} else {
				log.Printf("warning: weather fetch failed for %s: %v", reg.IsoCode, err)
			}
		}
	}

	// 6. Air Quality (from OpenAQ)
	if reg.Features.AirQuality && countryData != nil && len(countryData.LatLng) == 2 {
		aq, err := fetchAirQuality(lat, lng)
		if err == nil {
			resp.Features.AirQuality = aq
		} else {
			log.Printf("warning: air quality fetch failed for %s: %v", reg.IsoCode, err)
			// Return unknown values as per spec
			resp.Features.AirQuality = &structs.AirQualityData{
				PM25:  -1,
				PM10:  -1,
				Level: "unknown",
			}
		}
	}

	// 7. Target Currencies (exchange rates)
	if len(reg.Features.TargetCurrencies) > 0 && baseCurrency != "" {
		rates, err := fetchExchangeRates(baseCurrency)
		if err == nil {
			filtered := make(map[string]float64)
			for _, target := range reg.Features.TargetCurrencies {
				if rate, ok := rates[target]; ok {
					filtered[target] = rate
				}
			}
			if len(filtered) > 0 {
				resp.Features.TargetCurrencies = filtered
			}
		} else {
			log.Printf("warning: exchange rates fetch failed for base %s: %v", baseCurrency, err)
		}
	}

	return resp, nil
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
