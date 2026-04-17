package api_fetching

import (
	"assignment2/cache"
	"assignment2/structs"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

var OpenAQHTTPClient = &http.Client{Timeout: 10 * time.Second}

// FetchAirQuality retrieves PM2,5 and PM10 from nearest stations within 25km.
func FetchAirQuality(lat, lng float64) (*structs.AirQualityData, error) {
	// Find stations within 25km
	locationURL := fmt.Sprintf("https://api.openaq.org/v3/locations?coordinates=%f,%f&radius=%d&limit=%d", lat, lng, openAQ_Radius_Meters, openAQ_location_limit)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	key := "loc_air_qual" + fmt.Sprintf("%.2f", lat) + "_" + fmt.Sprintf("%.2f", lng)
	data, cacheHit, err := cache.GetCache[*structs.AirQualityData](ctx, key)
	if err != nil {
		return nil, err
	}
	if cacheHit {
		var cached structs.AirQualityData
		b, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, &cached); err != nil {
			return nil, err
		}
		return &cached, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, locationURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", os.Getenv("OPENAQ_API_KEY"))
	resp, err := OpenAQHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			log.Printf("error closing body (locations) in fetchAirQuality: %v", cerr)
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		log.Printf("non-200 response. Status: %d, Body: %s", resp.StatusCode, body)
		return nil, fmt.Errorf("OpenAQ locations returned %d", resp.StatusCode)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Parses full location response to keep sensor information
	var locResp struct {
		Results []struct {
			ID      int `json:"id"`
			Sensors []struct {
				ID        int `json:"id"`
				Parameter struct {
					Name string `json:"name"`
				} `json:"parameter"`
			} `json:"sensors"`
		} `json:"results"`
	}
	if err := json.Unmarshal(bodyBytes, &locResp); err != nil {
		return nil, err
	}

	if len(locResp.Results) == 0 {
		log.Println("no stations found in API response")
		return nil, fmt.Errorf("no stations within 25km")
	}

	// Builds a sensor ID parameter name map for the first station
	sensorMap := make(map[int]string)
	for _, sensor := range locResp.Results[0].Sensors {
		sensorMap[sensor.ID] = sensor.Parameter.Name
	}

	stationID := locResp.Results[0].ID
	latestURL := fmt.Sprintf("https://api.openaq.org/v3/locations/%d/latest?limit=%d", stationID, openAQ_location_limit)

	req2, err := http.NewRequestWithContext(ctx, http.MethodGet, latestURL, nil)
	if err != nil {
		return nil, err
	}
	req2.Header.Set("X-API-Key", os.Getenv("OPENAQ_API_KEY"))
	resp2, err := OpenAQHTTPClient.Do(req2)
	if err != nil {
		return nil, err
	}
	defer func() {
		if cerr := resp2.Body.Close(); cerr != nil {
			log.Printf("error closing body (latest) in fetchAirQuality: %v", cerr)
		}
	}()

	if resp2.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp2.Body)
		log.Printf("non-200 latest response. Status: %d, Body: %s", resp2.StatusCode, body)
		return nil, fmt.Errorf("OpenAQ latest returned %d", resp2.StatusCode)
	}

	bodyBytes2, err := io.ReadAll(resp2.Body)
	if err != nil {
		return nil, err
	}

	// Parses latest response with a flat list of measurements
	var latestResp struct {
		Results []struct {
			SensorsID int     `json:"sensorsId"`
			Value     float64 `json:"value"`
		} `json:"results"`
	}
	if err := json.Unmarshal(bodyBytes2, &latestResp); err != nil {
		return nil, err
	}

	if len(latestResp.Results) == 0 {
		log.Println("no measurements at station")
		return nil, fmt.Errorf("no measurements at station")
	}

	var pm25, pm10 float64
	pm25Set, pm10Set := false, false
	for _, m := range latestResp.Results {
		paramName, ok := sensorMap[m.SensorsID]
		if !ok {
			continue
		}
		switch paramName {
		case "pm25":
			pm25 = m.Value
			pm25Set = true
		case "pm10":
			pm10 = m.Value
			pm10Set = true
		}
	}
	if !pm25Set && !pm10Set {
		log.Println("no pm25 or pm10 data in measurements")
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

	result := &structs.AirQualityData{
		PM25:  pm25,
		PM10:  pm10,
		Level: level,
	}

	// Stores in cache (ignore error or log it)
	if err := cache.SetCache(ctx, key, result, 10*time.Minute); err != nil {
		log.Println("Failed to cache data:", err)
	}

	return result, nil
}
