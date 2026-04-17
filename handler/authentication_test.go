package handler

import (
	"assignment2/database"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// ---------- Helpers ----------

func deleteAPIKey(t *testing.T, key string) {
	t.Helper()
	client, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("firestore client error: %v", err)
	}
	client.Collection("apikeys").Doc(key).Delete(database.GetFirebaseContext())
}

// ---------- POST /auth/ ----------

func TestAuthHandler_Post_ValidBody(t *testing.T) {
	body := map[string]string{
		"name":  "Test User",
		"email": "test@example.com",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, AUTH_PATH, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	AuthenticationHandler(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d — body: %s", w.Code, w.Body.String())
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["key"] == "" {
		t.Errorf("expected key in response")
	}
	if resp["createdAt"] == "" {
		t.Errorf("expected createdAt in response")
	}

	// Cleanup
	deleteAPIKey(t, resp["key"])
}

func TestAuthHandler_Post_MissingName(t *testing.T) {
	body := map[string]string{
		"email": "test@example.com",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, AUTH_PATH, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	AuthenticationHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestAuthHandler_Post_MissingEmail(t *testing.T) {
	body := map[string]string{
		"name": "Test User",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, AUTH_PATH, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	AuthenticationHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestAuthHandler_Post_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, AUTH_PATH, bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	AuthenticationHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestAuthHandler_Post_WhitespaceNameAndEmail(t *testing.T) {
	body := map[string]string{
		"name":  "   ",
		"email": "   ",
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, AUTH_PATH, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	AuthenticationHandler(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for whitespace-only fields, got %d", w.Code)
	}
}

func TestAuthHandler_Post_MethodNotAllowed(t *testing.T) {
	methods := []string{http.MethodGet, http.MethodPut, http.MethodPatch}
	for _, method := range methods {
		t.Run(method+" not allowed", func(t *testing.T) {
			req := httptest.NewRequest(method, AUTH_PATH, nil)
			w := httptest.NewRecorder()

			AuthenticationHandler(w, req)

			if w.Code != http.StatusMethodNotAllowed {
				t.Fatalf("expected 405, got %d", w.Code)
			}
		})
	}
}

// ---------- DELETE /auth/{key} ----------

func TestAuthHandler_Delete_ExistingKey(t *testing.T) {
	// Først POST for å opprette en key
	body := map[string]string{"name": "Delete Test", "email": "delete@example.com"}
	b, _ := json.Marshal(body)
	postReq := httptest.NewRequest(http.MethodPost, AUTH_PATH, bytes.NewReader(b))
	postReq.Header.Set("Content-Type", "application/json")
	postW := httptest.NewRecorder()
	AuthenticationHandler(postW, postReq)

	var created map[string]string
	json.NewDecoder(postW.Body).Decode(&created)
	key := created["key"]

	// Så DELETE på den keyen
	req := httptest.NewRequest(http.MethodDelete, AUTH_PATH+key, nil)
	req.URL.Path = AUTH_PATH + key
	w := httptest.NewRecorder()

	AuthenticationHandler(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected 204, got %d — body: %s", w.Code, w.Body.String())
	}

	// Cleanup
	deleteAPIKey(t, key)
}

func TestAuthHandler_Delete_NonExistingKey(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, AUTH_PATH+"sk-envdash-doesnotexist", nil)
	req.URL.Path = AUTH_PATH + "sk-envdash-doesnotexist"
	w := httptest.NewRecorder()

	AuthenticationHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

func TestAuthHandler_Delete_MethodNotAllowed(t *testing.T) {
	methods := []string{http.MethodGet, http.MethodPost, http.MethodPatch}
	for _, method := range methods {
		t.Run(method+" not allowed on key path", func(t *testing.T) {
			req := httptest.NewRequest(method, AUTH_PATH+"some-key", nil)
			req.URL.Path = AUTH_PATH + "some-key"
			w := httptest.NewRecorder()

			AuthenticationHandler(w, req)

			if w.Code != http.StatusMethodNotAllowed {
				t.Fatalf("expected 405, got %d", w.Code)
			}
		})
	}
}

// ---------- Key format ----------

func TestAuthHandler_Post_KeyFormat(t *testing.T) {
	body := map[string]string{"name": "Format Test", "email": "format@example.com"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, AUTH_PATH, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	AuthenticationHandler(w, req)

	var resp map[string]string
	json.NewDecoder(w.Body).Decode(&resp)

	key := resp["key"]
	if len(key) < len("sk-envdash-") {
		t.Fatalf("key too short: %s", key)
	}
	if key[:11] != "sk-envdash-" {
		t.Errorf("expected key to start with sk-envdash-, got %s", key)
	}

	deleteAPIKey(t, key)
}
