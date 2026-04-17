package handler

import (
	"assignment2/api_fetching"
	"assignment2/database"
	"assignment2/structs"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// ---------- Fake API servers ----------

func newFakeCountryServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"name":       map[string]string{"common": "Norway"},
			"cca2":       "NO",
			"capital":    []string{"Oslo"},
			"latlng":     []float64{62.0, 10.0},
			"population": 5379475,
			"area":       323802.0,
			"currencies": map[string]interface{}{"NOK": map[string]string{}},
		})
	}))
}

func newFakeWeatherServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"daily": map[string]interface{}{
				"temperature_2m_mean": []float64{1.0, 2.0, 3.0},
				"precipitation_sum":   []float64{0.1, 0.2, 0.3},
			},
		})
	}))
}

func newFakeAirQualityServer(locationBody, latestBody string) *httptest.Server {
	callCount := 0
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if callCount == 0 {
			w.Write([]byte(locationBody))
		} else {
			w.Write([]byte(latestBody))
		}
		callCount++
	}))
}

func newFakeCurrencyServer() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"rates": map[string]float64{
				"EUR": 0.087,
				"USD": 0.095,
				"SEK": 0.978,
			},
		})
	}))
}

// ---------- Helpers ----------

func seedDashboardRegistration(t *testing.T, id string) {
	t.Helper()
	client, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("firestore client error: %v", err)
	}
	ctx := database.GetFirebaseContext()

	reg := structs.Registration{
		ID:         id,
		Country:    "Norway",
		IsoCode:    "no", // handler makes isoCode lowercase and seed with uppercase to test this
		LastChange: time.Now().Format("20060102 15:04"),
		Features: structs.Features{
			Temperature:      true,
			Precipitation:    true,
			AirQuality:       true,
			Capital:          true,
			Coordinates:      true,
			Population:       true,
			Area:             true,
			TargetCurrencies: []string{"EUR", "USD", "SEK"},
		},
	}
	if _, err := client.Collection("registrations").Doc(id).Set(ctx, reg); err != nil {
		t.Fatalf("failed to seed dashboard registration: %v", err)
	}
}

func deleteDashboardRegistration(t *testing.T, id string) {
	t.Helper()
	client, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("firestore client error: %v", err)
	}
	ctx := database.GetFirebaseContext()
	client.Collection("registrations").Doc(id).Delete(ctx)
}

// ---------- Tests ----------

func TestDashboardHandler_MethodNotAllowed(t *testing.T) {
	methods := []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch}

	for _, method := range methods {
		t.Run(method+" not allowed", func(t *testing.T) {
			req := httptest.NewRequest(method, DASHBOARDS_PATH+"test-id", nil)
			req.URL.Path = DASHBOARDS_PATH + "test-id"
			w := httptest.NewRecorder()

			DashboardHandler(w, req)

			if w.Code != http.StatusNotImplemented {
				t.Fatalf("expected 501, got %d", w.Code)
			}
		})
	}
}

func TestDashboardHandler_NotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, DASHBOARDS_PATH+"does-not-exist", nil)
	req.URL.Path = DASHBOARDS_PATH + "does-not-exist"
	w := httptest.NewRecorder()

	DashboardHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestDashboardHandler_ValidDashboard(t *testing.T) {
	// Set up fake API servers
	fakeCountry := newFakeCountryServer()
	defer fakeCountry.Close()

	fakeWeather := newFakeWeatherServer()
	defer fakeWeather.Close()

	fakeAQ := newFakeAirQualityServer(
		`{"results":[{"id":123}]}`,
		`{"results":[{"measurements":[{"parameter":"pm25","value":8.4},{"parameter":"pm10","value":14.2}]}]}`,
	)
	defer fakeAQ.Close()

	fakeCurrency := newFakeCurrencyServer()
	defer fakeCurrency.Close()

	// Replace the real API clients with our fake servers
	api_fetching.RestCountriesHTTPClient = newClientForServer(fakeCountry)
	api_fetching.OpenMeteoHTTPClient = newClientForServer(fakeWeather)
	api_fetching.OpenAQHTTPClient = newClientForServer(fakeAQ)
	api_fetching.CurrencyHTTPClient = newClientForServer(fakeCurrency)

	// Seed a dashboard registration in Firestore
	regID := "dashboard-test-001"
	seedDashboardRegistration(t, regID)
	defer deleteDashboardRegistration(t, regID)

	req := httptest.NewRequest(http.MethodGet, DASHBOARDS_PATH+regID, nil)
	req.URL.Path = DASHBOARDS_PATH + regID
	w := httptest.NewRecorder()

	DashboardHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	var resp structs.DashboardResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode dashboard response: %v", err)
	}

	if resp.Country == "" {
		t.Errorf("expected country to be set")
	}
	if resp.LastRetrieval == "" {
		t.Errorf("expected lastRetrieval to be set")
	}
}

func TestDashboardHandler_NoIDReturnsUsage(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, DASHBOARDS_PATH, nil)
	req.URL.Path = DASHBOARDS_PATH
	w := httptest.NewRecorder()

	DashboardHandler(w, req)

	// Handler returns 200 with usage instructions if no ID is provided, but we just want to check that it's not an error
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

// newClientForServer makes a http.Client that rewrites all requests to go to the given test server, regardless of the URL
// This allows us to test the handler with fake API servers without changing the handler code.
func newClientForServer(s *httptest.Server) *http.Client {
	return &http.Client{
		Transport: rewriteTransport{base: http.DefaultTransport, target: s.URL},
		Timeout:   5 * time.Second,
	}
}

type rewriteTransport struct {
	base   http.RoundTripper
	target string
}

func (t rewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme = "http"
	req.URL.Host = t.target[len("http://"):]
	return t.base.RoundTrip(req)
}
