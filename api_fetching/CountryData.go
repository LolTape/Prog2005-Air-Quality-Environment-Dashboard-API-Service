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

var RestCountriesHTTPClient = &http.Client{Timeout: 10 * time.Second}

// FetchCountryData retrieves country information from REST Countries API.
func FetchCountryData(isoCode string) (*structs.CountryData, error) {
	url := fmt.Sprintf("http://129.241.150.113:8080/v3.1/alpha/%s?fields=name,cca2,capital,latlng,population,area,currencies", isoCode)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	key := ("country_" + isoCode)
	data, cacheHit, err := cache.GetCache[structs.CountryData](ctx, key)
	if err != nil {
		return nil, err
	}

	if cacheHit {
		var cached structs.CountryData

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
	resp, err := RestCountriesHTTPClient.Do(req)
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

	result := &structs.CountryData{
		Name:       raw.Name,
		CCA2:       raw.CCA2,
		Capital:    raw.Capital,
		LatLng:     raw.LatLng,
		Population: raw.Population,
		Area:       raw.Area,
		Currencies: currencies,
	}

	// Store in cache (ignore error or log it)
	if err := cache.SetCache(ctx, key, result, 10*time.Minute); err != nil {
		log.Println("Failed to cache data:", err)
	}

	return result, nil
}
