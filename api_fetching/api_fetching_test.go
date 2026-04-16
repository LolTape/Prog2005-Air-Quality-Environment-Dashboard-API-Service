package api_fetching

import (
	"assignment2/database"
	"context"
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
