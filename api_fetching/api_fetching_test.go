package api_fetching

import (
	"net/http"
	"net/http/httptest"
	"strings"
)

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
