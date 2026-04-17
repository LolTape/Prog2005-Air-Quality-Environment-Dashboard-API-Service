package handler

import (
	"assignment2/database"
	"assignment2/structs"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"google.golang.org/api/iterator"
)

func clearNotificationsCollection(t *testing.T) {
	t.Helper()

	client, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("failed to get firestore client: %v", err)
	}
	ctx := database.GetFirebaseContext()

	iter := client.Collection("notifications").Documents(ctx)

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			t.Fatalf("failed to iterate notifications: %v", err)
		}

		if _, err := doc.Ref.Delete(ctx); err != nil {
			t.Fatalf("failed to delete notification %s: %v", doc.Ref.ID, err)
		}
	}
}

func createTestNotification(t *testing.T, reg structs.WebhookRegistration) string {
	t.Helper()

	if reg.ID == "" {
		reg.ID = generateNotificationID()
	}

	client, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("failed to get firestore client: %v", err)
	}
	ctx := database.GetFirebaseContext()

	if _, err := client.Collection("notifications").Doc(reg.ID).Set(ctx, reg); err != nil {
		t.Fatalf("failed to seed notification: %v", err)
	}

	return reg.ID
}

// ---------- POST /notifications/ ----------

func TestPostNotification(t *testing.T) {
	clearNotificationsCollection(t)

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name: "valid lifecycle notification",
			body: map[string]interface{}{
				"url":     "https://example.com/webhook",
				"country": "NO",
				"event":   "INVOKE",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "valid threshold notification",
			body: map[string]interface{}{
				"url":     "https://example.com/webhook",
				"country": "NO",
				"event":   "THRESHOLD",
				"threshold": map[string]interface{}{
					"field":    "pm25",
					"operator": ">",
					"value":    35.0,
				},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name:       "invalid json body",
			body:       nil, // handled specially in test to send invalid JSON
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "missing url",
			body: map[string]interface{}{
				"country": "NO",
				"event":   "INVOKE",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid event",
			body: map[string]interface{}{
				"url":     "https://example.com/webhook",
				"country": "NO",
				"event":   "SOMETHING_ELSE",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "threshold without object",
			body: map[string]interface{}{
				"url":     "https://example.com/webhook",
				"country": "NO",
				"event":   "THRESHOLD",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "threshold invalid field",
			body: map[string]interface{}{
				"url":     "https://example.com/webhook",
				"country": "NO",
				"event":   "THRESHOLD",
				"threshold": map[string]interface{}{
					"field":    "invalid",
					"operator": ">",
					"value":    10.0,
				},
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "threshold invalid operator",
			body: map[string]interface{}{
				"url":     "https://example.com/webhook",
				"country": "NO",
				"event":   "THRESHOLD",
				"threshold": map[string]interface{}{
					"field":    "pm25",
					"operator": "!=",
					"value":    10.0,
				},
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var req *http.Request

			if tc.body == nil {
				// invalid JSON: use a string that cannot be parsed as JSON
				req = httptest.NewRequest(http.MethodPost, NOTIFICATIONS_PATH, bytes.NewBufferString("{invalid json"))
			} else {
				b, err := json.Marshal(tc.body)
				if err != nil {
					t.Fatalf("failed to marshal body: %v", err)
				}
				req = httptest.NewRequest(http.MethodPost, NOTIFICATIONS_PATH, bytes.NewReader(b))
			}

			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			NotificationsHandler(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d, body: %s", tc.wantStatus, w.Code, w.Body.String())
			}

			if tc.wantStatus == http.StatusCreated {
				var resp map[string]string
				if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}
				if resp["id"] == "" {
					t.Fatalf("expected id in response")
				}
			}
		})
	}
}

// ---------- GET /notifications/{id} & /notifications/ ----------

func TestGetNotificationByID(t *testing.T) {
	clearNotificationsCollection(t)

	// seed one notification
	id := createTestNotification(t, structs.WebhookRegistration{
		URL:     "https://example.com/webhook",
		Country: "NO",
		Event:   "INVOKE",
	})

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "existing id returns 200",
			path:       NOTIFICATIONS_PATH + id,
			wantStatus: http.StatusOK,
		},
		{
			name:       "unknown id returns 404",
			path:       NOTIFICATIONS_PATH + "does-not-exist",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.URL.Path = tc.path

			w := httptest.NewRecorder()
			NotificationsHandler(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d, body: %s", tc.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}

func TestListNotifications(t *testing.T) {
	clearNotificationsCollection(t)

	// seed to docs
	createTestNotification(t, structs.WebhookRegistration{
		URL:     "https://example.com/webhook1",
		Country: "NO",
		Event:   "INVOKE",
	})
	createTestNotification(t, structs.WebhookRegistration{
		URL:     "https://example.com/webhook2",
		Country: "SE",
		Event:   "REGISTER",
	})

	req := httptest.NewRequest(http.MethodGet, NOTIFICATIONS_PATH, nil)
	w := httptest.NewRecorder()

	NotificationsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d, body: %s", w.Code, w.Body.String())
	}

	var got []structs.WebhookRegistration
	if err := json.NewDecoder(w.Body).Decode(&got); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(got) != 2 {
		t.Fatalf("expected 2 notifications, got %d", len(got))
	}
}

// ---------- DELETE /notifications/{id} ----------

func TestDeleteNotificationByID(t *testing.T) {
	clearNotificationsCollection(t)

	// seed one notification to delete
	id := createTestNotification(t, structs.WebhookRegistration{
		URL:     "https://example.com/webhook",
		Country: "NO",
		Event:   "INVOKE",
	})

	tests := []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "delete existing returns 204",
			path:       NOTIFICATIONS_PATH + id,
			wantStatus: http.StatusNoContent,
		},
		{
			name:       "delete missing returns 404",
			path:       NOTIFICATIONS_PATH + "does-not-exist",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodDelete, tc.path, nil)
			req.URL.Path = tc.path
			w := httptest.NewRecorder()

			NotificationsHandler(w, req)

			if w.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d, body: %s", tc.wantStatus, w.Code, w.Body.String())
			}
		})
	}
}

// ---------- Method not allowed ----------

func TestNotificationsHandler_MethodNotAllowed(t *testing.T) {
	tests := []struct {
		name   string
		method string
		path   string
	}{
		{"PUT on collection", http.MethodPut, NOTIFICATIONS_PATH},
		{"POST on ID path", http.MethodPost, NOTIFICATIONS_PATH + "someid"},
		{"PUT on ID path", http.MethodPut, NOTIFICATIONS_PATH + "someid"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.URL.Path = tc.path
			w := httptest.NewRecorder()

			NotificationsHandler(w, req)

			if w.Code != http.StatusMethodNotAllowed {
				t.Fatalf("expected 405, got %d, body: %s", w.Code, w.Body.String())
			}
		})
	}
}
