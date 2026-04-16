package api_fetching

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

var CurrencyHTTPClient = &http.Client{Timeout: 10 * time.Second}

// FetchExchangeRates retrieves exchange rates for a given base currency.
func FetchExchangeRates(baseCurrency string) (map[string]float64, error) {
	url := fmt.Sprintf("http://129.241.150.113:9090/currency/%s", baseCurrency)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := CurrencyHTTPClient.Do(req)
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
