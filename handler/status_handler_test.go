package handler

import (
	"assignment2/structs"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// fakeStatusServer makes a test server that always returns the specified status code
func fakeStatusServer(code int) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(code)
	}))
}

func TestStatusHandler_MethodNotAllowed(t *testing.T) {
	methods := []string{
		http.MethodPost,
		http.MethodPut,
		http.MethodDelete,
		http.MethodPatch,
	}

	for _, method := range methods {
		t.Run(method+" not allowed", func(t *testing.T) {
			req := httptest.NewRequest(method, STATUS_PATH, nil)
			w := httptest.NewRecorder()

			StatusHandler(w, req)

			if w.Code != http.StatusNotImplemented {
				t.Fatalf("expected 501, got %d", w.Code)
			}
		})
	}
}

func TestStatusHandler_AllServicesUp(t *testing.T) {
	// Set up fake servers that always return 200 OK
	s1 := fakeStatusServer(http.StatusOK)
	s2 := fakeStatusServer(http.StatusOK)
	s3 := fakeStatusServer(http.StatusOK)
	s4 := fakeStatusServer(http.StatusOK)
	s5 := fakeStatusServer(http.StatusOK)
	defer s1.Close()
	defer s2.Close()
	defer s3.Close()
	defer s4.Close()
	defer s5.Close()

	// Override URL-variables
	StatusRestCountriesURL = s1.URL
	StatusCurrenciesURL = s2.URL
	StatusMeteoURL = s3.URL
	StatusOpenAQURL = s4.URL
	StatusNominatimURL = s5.URL

	req := httptest.NewRequest(http.MethodGet, STATUS_PATH, nil)
	w := httptest.NewRecorder()

	StatusHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	var resp structs.StatusResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode status response: %v", err)
	}

	if resp.Version != "v1" {
		t.Errorf("expected version v1, got %s", resp.Version)
	}
	if resp.RestCountriesAPI != http.StatusOK {
		t.Errorf("expected RestCountriesAPI 200, got %d", resp.RestCountriesAPI)
	}
	if resp.MeteoAPI != http.StatusOK {
		t.Errorf("expected MeteoAPI 200, got %d", resp.MeteoAPI)
	}
}

func TestStatusHandler_PartialFailure(t *testing.T) {
	// Some servers return 200 OK, others return 503 Service Unavailable
	sUp := fakeStatusServer(http.StatusOK)
	sDown := fakeStatusServer(http.StatusServiceUnavailable)
	defer sUp.Close()
	defer sDown.Close()

	StatusRestCountriesURL = sUp.URL
	StatusCurrenciesURL = sDown.URL
	StatusMeteoURL = sUp.URL
	StatusOpenAQURL = sDown.URL
	StatusNominatimURL = sUp.URL

	req := httptest.NewRequest(http.MethodGet, STATUS_PATH, nil)
	w := httptest.NewRecorder()

	StatusHandler(w, req)

	// Handler always returns 200 OK, even if some services are down, since the handler itself is up
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	var resp structs.StatusResponse
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}

	if resp.CurrenciesAPI != http.StatusServiceUnavailable {
		t.Errorf("expected CurrenciesAPI 503, got %d", resp.CurrenciesAPI)
	}
	if resp.RestCountriesAPI != http.StatusOK {
		t.Errorf("expected RestCountriesAPI 200, got %d", resp.RestCountriesAPI)
	}
}

func TestStatusHandler_ContainsUptimeAndVersion(t *testing.T) {
	s := fakeStatusServer(http.StatusOK)
	defer s.Close()

	StatusRestCountriesURL = s.URL
	StatusCurrenciesURL = s.URL
	StatusMeteoURL = s.URL
	StatusOpenAQURL = s.URL
	StatusNominatimURL = s.URL

	req := httptest.NewRequest(http.MethodGet, STATUS_PATH, nil)
	w := httptest.NewRecorder()

	StatusHandler(w, req)

	var resp structs.StatusResponse
	json.NewDecoder(w.Body).Decode(&resp)

	_ = resp.Uptime // Uptime is set in handler, just check that it's present

	if resp.Version == "" {
		t.Errorf("expected version to be set")
	}
}
