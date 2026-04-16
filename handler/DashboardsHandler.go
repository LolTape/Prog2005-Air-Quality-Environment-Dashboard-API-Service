package handler

import (
	"assignment2/internal"
	"assignment2/structs"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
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
	id := fullPath[len(prefix):]

	id = strings.ToLower(id)

	// Gets registration from Firebase
	reg, err := internal.GetRegistration(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf(`{"error":"configuration not found: %s"}`, err.Error()), http.StatusNotFound)
		return
	}

	// Builds dashboard response and returns even if it fails halfway
	dashboard, err := buildDashboard(&reg)
	if err != nil {
		log.Println("failed to build dashboard: ", err)
	}

	// Sends response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(dashboard); err != nil {
		log.Printf("failed to encode dashboard response: %v", err)
	}

}

// buildDashboard fills a DashboardResponse from a Registration and live external data.
func buildDashboard(reg *structs.Registration) (*structs.DashboardResponse, error) {
	// Fetch basic country data (needed for coordinates, capital, population, area, currencies)
	countryData, err := fetchCountryData(reg.IsoCode)
	if err != nil {
		log.Printf("warning: could not fetch country data for %s: %v", reg.IsoCode, err)
		// Continues with partial data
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
		// Extracts first currency code as base currency
		for code := range countryData.Currencies {
			baseCurrency = code
			break
		}
	}

	// Capital
	if reg.Features.Capital {
		if capital != "" {
			resp.Features.Capital = &capital
		}
	}

	// Coordinates
	if reg.Features.Coordinates && countryData != nil && len(countryData.LatLng) == 2 {
		resp.Features.Coordinates = &structs.Coordinates{
			Latitude:  lat,
			Longitude: lng,
		}
	}

	// Population
	if reg.Features.Population && population > 0 {
		resp.Features.Population = &population
	}

	// Area
	if reg.Features.Area && area > 0 {
		resp.Features.Area = &area
	}

	// Temperature & Precipitation (from Open-Meteo)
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

	// Air Quality (from OpenAQ)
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

	// Target Currencies (exchange rates)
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

// fetchCountryData retrieves country information from REST Countries API.
func fetchCountryData(isoCode string) (*structs.CountryData, error) {
	url := fmt.Sprintf("http://129.241.150.113:8080/v3.1/alpha/%s?fields=name,cca2,capital,latlng,population,area,currencies", isoCode)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			log.Printf("error closing body in fetchCountryData: %v", cerr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("REST Countries returned %d", resp.StatusCode)
	}

	var raw struct {
		Name struct {
			Common string `json:"common"`
		} `json:"name"`
		CCA2       string    `json:"cca2"`
		Capital    []string  `json:"capital"`
		LatLng     []float64 `json:"latlng"`
		Population int64     `json:"population"`
		Area       float64   `json:"area"`
		Currencies map[string]struct {
			Currency string
		} `json:"currencies"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	// extract currency codes from only keys
	currencies := make(map[string]struct{})
	for k := range raw.Currencies {
		currencies[k] = struct{}{}
	}

	return &structs.CountryData{
		Name:       raw.Name,
		CCA2:       raw.CCA2,
		Capital:    raw.Capital,
		LatLng:     raw.LatLng,
		Population: raw.Population,
		Area:       raw.Area,
		Currencies: currencies,
	}, nil
}

// fetchWeather retrieves 7‑day forecast from Open‑Meteo.
func fetchWeather(lat, lng float64) (*structs.WeatherData, error) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&daily=temperature_2m_mean,precipitation_sum&timezone=auto", lat, lng)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			log.Printf("error closing body in fetchWeather: %v", cerr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Open-Meteo returned %d", resp.StatusCode)
	}

	var raw struct {
		Daily struct {
			TemperatureMean  []float64 `json:"temperature_2m_mean"`
			PrecipitationSum []float64 `json:"precipitation_sum"`
		} `json:"daily"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	weather := &structs.WeatherData{}
	if len(raw.Daily.TemperatureMean) > 0 {
		sum := 0.0
		for _, t := range raw.Daily.TemperatureMean {
			sum += t
		}
		mean := sum / float64(len(raw.Daily.TemperatureMean))
		weather.TemperatureMean = &mean
	}
	if len(raw.Daily.PrecipitationSum) > 0 {
		sum := 0.0
		for _, p := range raw.Daily.PrecipitationSum {
			sum += p
		}
		mean := sum / float64(len(raw.Daily.PrecipitationSum))
		weather.PrecipitationMean = &mean
	}
	return weather, nil
}

// fetchAirQuality retrieves PM2,5 and PM10 from nearest stations within 25km.
func fetchAirQuality(lat, lng float64) (*structs.AirQualityData, error) {
	// Find stations within 25km
	locationURL := fmt.Sprintf("https://api.openaq.org/v3/locations?coordinates=%f,%f&radius=%d&limit=%d&page=%d", lat, lng, openAQ_Radius_Meters, openAQ_location_limit, openAQ_latest_rows_limit)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, locationURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", os.Getenv("OPENAQ_API_KEY"))
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			log.Printf("error closing body (locations) in fetchAirQuality: %v", cerr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenAQ locations returned %d", resp.StatusCode)
	}
	var locResp struct {
		Results []struct {
			ID int `json:"id"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&locResp); err != nil {
		return nil, err
	}
	if len(locResp.Results) == 0 {
		return nil, fmt.Errorf("no stations within 25km")
	}

	//Gets latest measurements from the first station
	stationID := locResp.Results[0].ID
	latestURL := fmt.Sprintf("https://api.openaq.org/v3/locations/%d", stationID)
	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return nil, err
	}
	req2.Header.Set("X-API-Key", os.Getenv("OPENAQ_API_KEY"))
	resp2, err := client.Do(req2)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp2.Body.Close(); cerr != nil {
			log.Printf("error closing body (latest) in fetchAirQuality: %v", cerr)
		}
	}()

	if resp2.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("OpenAQ latest returned %d", resp2.StatusCode)
	}
	var latestResp struct {
		Results []struct {
			Measurements []struct {
				Parameter string  `json:"parameter"`
				Value     float64 `json:"value"`
			} `json:"measurements"`
		} `json:"results"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&latestResp); err != nil {
		return nil, err
	}
	if len(latestResp.Results) == 0 {
		return nil, fmt.Errorf("no measurements at station")
	}

	var pm25, pm10 float64
	pm25Set, pm10Set := false, false
	for _, m := range latestResp.Results[0].Measurements {
		switch m.Parameter {
		case "pm25":
			pm25 = m.Value
			pm25Set = true
		case "pm10":
			pm10 = m.Value
			pm10Set = true
		}
	}
	if !pm25Set && !pm10Set {
		return nil, fmt.Errorf("no pm25 or pm10 data")
	}
	// Determines level based on EPA AQI for PM2.5
	level := "Good"
	if pm25 > 35.4 {
		level = "Moderate"
	}
	if pm25 > 55.4 {
		level = "Unhealthy for Sensitive Groups"
	}
	if pm25 > 150.4 {
		level = "Unhealthy"
	}
	if pm25 > 250.4 {
		level = "Very Unhealthy"
	}
	if pm25 > 350.4 {
		level = "Hazardous"
	}

	return &structs.AirQualityData{
		PM25:  pm25,
		PM10:  pm10,
		Level: level,
	}, nil
}

// fetchExchangeRates retrieves exchange rates for a given base currency.
func fetchExchangeRates(baseCurrency string) (map[string]float64, error) {
	url := fmt.Sprintf("http://129.241.150.113:9090/currency/%s", baseCurrency)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			log.Printf("error closing body in fetchExchangeRates: %v", cerr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Currency API returned %d", resp.StatusCode)
	}
	var ratesResp struct {
		Rates map[string]float64 `json:"rates"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&ratesResp); err != nil {
		return nil, err
	}
	return ratesResp.Rates, nil
}

//{
//	"country": "Norway",
//	"isoCode": "NO",
//	"features": {
//	"temperature": -1.2,
//		"precipitation": 0.80,
//		"airQuality": {
//		"pm25": 8.4,
//			"pm10": 14.2,
//			"level": "Good"
//	},
//	"capital": "Oslo",
//		"coordinates": {
//		"latitude": 62.0,
//			"longitude": 10.0
//	},
//	"population": 5379475,
//		"area": 323802.0,
//		"targetCurrencies": {
//		"EUR": 0.087701,
//			"USD": 0.095184,
//			"SEK": 0.978272
//	}
//},
//	"lastRetrieval": "20250301 18:15"
//}

//}
