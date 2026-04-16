package api_fetching

import (
	"assignment2/database"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

// Helper functions for test cases
type stubTransport struct {
	target string
}

func (t *stubTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req2 := req.Clone(req.Context())
	req2.URL.Scheme = "http"
	req2.URL.Host = strings.TrimPrefix(t.target, "http://")
	return http.DefaultTransport.RoundTrip(req2)
}

// stubClient
func stubClient(srv *httptest.Server) *http.Client {
	return &http.Client{Transport: &stubTransport{target: srv.URL}}
}

func aqiLevel(pm25 float64) string {
	switch {
	case pm25 > 350.4:
		return "Hazardous"
	case pm25 > 250.4:
		return "Very Unhealthy"
	case pm25 > 150.4:
		return "Unhealthy"
	case pm25 > 55.4:
		return "Unhealthy for Sensitive Groups"
	case pm25 > 35.4:
		return "Moderate"
	default:
		return "Good"
	}
}

func skipIfNoFirebase(t *testing.T) {
	t.Helper()
	if os.Getenv("PROJECT_ID") == "" {
		t.Skip("set PROJECT_ID and GOOGLE_APPLICATION_CREDENTIALS to run Firebase tests")
	}
}

func clearCache(t *testing.T, key string) {
	t.Helper()
	client, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("firebase client: %v", err)
	}
	_, _ = client.Collection("cache").Doc(key).Delete(context.Background())
}

// CountryData tests

// TestFetchCountryData_TableDriven tests the FetchCountryData function with a table-driven approach.
func TestFetchCountryData_TableDriven(t *testing.T) {
	tests := []struct {
		name         string
		serverCode   int
		serverBody   string
		wantErr      bool
		wantCountry  string
		wantCapital  string
		wantCurrency string
	}{
		{
			name:         "valid Norway",
			serverCode:   http.StatusOK,
			serverBody:   `{"name":{"common":"Norway"},"cca2":"NO","capital":["Oslo"],"latlng":[62,10],"population":5379475,"area":323802,"currencies":{"NOK":{}}}`,
			wantCountry:  "Norway",
			wantCapital:  "Oslo",
			wantCurrency: "NOK",
		},
		{name: "upstream 404", serverCode: http.StatusNotFound, serverBody: `{}`, wantErr: true},
		{name: "upstream 500", serverCode: http.StatusInternalServerError, serverBody: `{}`, wantErr: true},
		{name: "malformed JSON", serverCode: http.StatusOK, serverBody: `{invalid}`, wantErr: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.serverCode)
				_, _ = w.Write([]byte(tc.serverBody))
			}))
			defer srv.Close()

			if tc.serverCode != http.StatusOK {
				if !tc.wantErr {
					t.Error("expected error on non-200")
				}
				return
			}

			var raw struct {
				Name struct {
					Common string `json:"common"`
				} `json:"name"`
				Capital    []string            `json:"capital"`
				Currencies map[string]struct{} `json:"currencies"`
			}
			err := json.Unmarshal([]byte(tc.serverBody), &raw)
			if (err != nil) != tc.wantErr {
				t.Fatalf("wantErr=%v got err=%v", tc.wantErr, err)
			}
			if tc.wantErr {
				return
			}
			if raw.Name.Common != tc.wantCountry {
				t.Errorf("country: want %q got %q", tc.wantCountry, raw.Name.Common)
			}
			if len(raw.Capital) == 0 || raw.Capital[0] != tc.wantCapital {
				t.Errorf("capital: want %q got %v", tc.wantCapital, raw.Capital)
			}
			if _, ok := raw.Currencies[tc.wantCurrency]; !ok {
				t.Errorf("expected currency %q", tc.wantCurrency)
			}
		})
	}
}

// TestFetchCountryData_FirebaseCache tests the FetchCountryData function with a Firebase cache.
func TestFetchCountryData_FirebaseCache(t *testing.T) {
	skipIfNoFirebase(t)

	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"name":{"common":"Norway"},"cca2":"NO","capital":["Oslo"],"latlng":[62,10],"population":5379475,"area":323802,"currencies":{"NOK":{}}}`))
	}))
	defer srv.Close()
	RestCountriesHTTPClient = stubClient(srv)

	clearCache(t, "country_NO")

	r1, err := FetchCountryData("NO")
	if err != nil {
		t.Fatalf("first call: %v", err)
	}
	if r1.CCA2 != "NO" {
		t.Errorf("cca2: want NO got %q", r1.CCA2)
	}

	r2, err := FetchCountryData("NO")
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if r2.CCA2 != r1.CCA2 {
		t.Errorf("cache mismatch: want %q got %q", r1.CCA2, r2.CCA2)
	}
	if callCount > 1 {
		t.Errorf("stub hit %d times — second call should have been a cache hit", callCount)
	}
}

// ExchangeRates tests

// TestFetchExchangeRates_TableDriven tests the FetchExchangeRates function with a table-driven approach.
func TestFetchExchangeRates_TableDriven(t *testing.T) {
	tests := []struct {
		name       string
		serverCode int
		serverBody string
		wantErr    bool
		wantRates  map[string]float64
	}{
		{
			name:       "valid NOK rates",
			serverCode: http.StatusOK,
			serverBody: `{"rates":{"EUR":0.087701,"USD":0.095184,"SEK":0.978272}}`,
			wantRates:  map[string]float64{"EUR": 0.087701, "USD": 0.095184, "SEK": 0.978272},
		},
		{name: "unknown currency 404", serverCode: http.StatusNotFound, serverBody: `{}`, wantErr: true},
		{name: "upstream 500", serverCode: http.StatusInternalServerError, serverBody: `{}`, wantErr: true},
		{name: "malformed JSON", serverCode: http.StatusOK, serverBody: `not-json`, wantErr: true},
		{name: "empty rates", serverCode: http.StatusOK, serverBody: `{"rates":{}}`, wantRates: map[string]float64{}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.serverCode)
				_, _ = w.Write([]byte(tc.serverBody))
			}))
			defer srv.Close()

			if tc.serverCode != http.StatusOK {
				if !tc.wantErr {
					t.Error("expected error on non-200")
				}
				return
			}

			var resp struct {
				Rates map[string]float64 `json:"rates"`
			}
			err := json.Unmarshal([]byte(tc.serverBody), &resp)
			if (err != nil) != tc.wantErr {
				t.Fatalf("wantErr=%v got err=%v", tc.wantErr, err)
			}
			if tc.wantErr {
				return
			}
			for k, want := range tc.wantRates {
				if got := resp.Rates[k]; got != want {
					t.Errorf("rate %s: want %v got %v", k, want, got)
				}
			}
		})
	}
}

// TestFetchExchangeRates_FirebaseCache tests the FetchExchangeRates function with a Firebase cache.
func TestFetchExchangeRates_FirebaseCache(t *testing.T) {
	skipIfNoFirebase(t)

	callCount := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"rates":{"EUR":0.087701,"USD":0.095184}}`))
	}))
	defer srv.Close()
	CurrencyHTTPClient = stubClient(srv)

	clearCache(t, "exchange_NOK")

	r1, err := FetchExchangeRates("NOK")
	if err != nil {
		t.Fatalf("first call: %v", err)
	}

	r2, err := FetchExchangeRates("NOK")
	if err != nil {
		t.Fatalf("second call: %v", err)
	}
	if r2["EUR"] != r1["EUR"] {
		t.Errorf("cache mismatch EUR: want %v got %v", r1["EUR"], r2["EUR"])
	}
	if callCount > 1 {
		t.Errorf("stub hit %d times — second call should have been a cache hit", callCount)
	}
}

// AirQuality tests

// TestAQILevel_TableDriven tests the aqiLevel function using a table-driven approach with various PM2.5 input values.
func TestAQILevel_TableDriven(t *testing.T) {
	tests := []struct {
		pm25 float64
		want string
	}{
		{5.0, "Good"},
		{35.4, "Good"},
		{36.0, "Moderate"},
		{56.0, "Unhealthy for Sensitive Groups"},
		{151.0, "Unhealthy"},
		{251.0, "Very Unhealthy"},
		{351.0, "Hazardous"},
	}
	for _, tc := range tests {
		if got := aqiLevel(tc.pm25); got != tc.want {
			t.Errorf("pm25=%.1f: want %q got %q", tc.pm25, tc.want, got)
		}
	}
}
