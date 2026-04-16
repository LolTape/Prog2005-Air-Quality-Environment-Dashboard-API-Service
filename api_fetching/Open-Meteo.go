package api_fetching

import (
	"assignment2/cache"
	"assignment2/structs"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

var OpenMeteoHTTPClient = &http.Client{Timeout: 10 * time.Second}

// FetchWeather retrieves 7‑day forecast from Open‑Meteo.
func FetchWeather(lat, lng float64) (*structs.WeatherData, error) {
	url := fmt.Sprintf("https://api.open-meteo.com/v1/forecast?latitude=%f&longitude=%f&daily=temperature_2m_mean,precipitation_sum&timezone=auto", lat, lng)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	key := "loc_meto_" + fmt.Sprintf("%.2f", lat) + "_" + fmt.Sprintf("%.2f", lng)
	data, cacheHit, err := cache.GetCache[*structs.WeatherData](ctx, key)
	if cacheHit {
		var cached structs.WeatherData

		b, err := json.Marshal(data)
		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(b, &cached); err != nil {
			return nil, err
		}

		return &cached, nil
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := OpenMeteoHTTPClient.Do(req)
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

	if err := cache.SetCache(ctx, key, weather, 10*time.Minute); err != nil {
		log.Println("Failed to cache data:", err)
	}

	return weather, nil
}
