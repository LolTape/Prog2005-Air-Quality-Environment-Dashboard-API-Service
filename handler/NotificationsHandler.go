package handler

import (
	"assignment2/database"
	"assignment2/structs"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"strings"

	"google.golang.org/api/iterator"
)

// errorResponse is used to send structured JSON error messages
type errorResponse struct {
	Error string `json:"error"`
}

// writeJSONError writes a JSON error response with the given status code and message
func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: msg})
}

// generateNotificationID creates a random 8-byte hex string, e.g. "3d7b9b07d3965eb4"
func generateNotificationID() string {
	bytes := make([]byte, 8)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// NotificationsHandler is the entry point for all /notifications/ requests.
// Routes based on whether an ID is present in the URL path and the HTTP method used.
func NotificationsHandler(w http.ResponseWriter, r *http.Request) {
	// Strip the base path to check if an ID was provided
	// "/envdash/v1/notifications/abc123" → "abc123"
	// "/envdash/v1/notifications/"       → ""
	id := strings.TrimPrefix(r.URL.Path, NOTIFICATIONS_PATH)

	if id == "" {
		switch r.Method {
		case http.MethodPost:
			handlePostNotification(w, r)
		case http.MethodGet:
			handleListNotifications(w, r)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}
	// ID present in path: handle single-document operations
	switch r.Method {
	case http.MethodGet:
		handleGetNotificationByID(w, r, id)
	case http.MethodDelete:
		handleDeleteNotificationByID(w, r, id)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handlePostNotification registers a new webhook in Firestore.
// Returns 201 Created with the generated ID, or 400 if validation fails.
func handlePostNotification(w http.ResponseWriter, r *http.Request) {
	var reg structs.WebhookRegistration

	if err := json.NewDecoder(r.Body).Decode(&reg); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// Trim and normalize input
	reg.URL = strings.TrimSpace(reg.URL)
	reg.Country = strings.TrimSpace(strings.ToUpper(reg.Country))
	reg.Event = strings.TrimSpace(strings.ToUpper(reg.Event))

	// Validate required fields
	if reg.URL == "" {
		writeJSONError(w, http.StatusBadRequest, "url is required")
		return
	}

	allowedEvents := map[string]bool{
		"REGISTER":  true,
		"CHANGE":    true,
		"DELETE":    true,
		"INVOKE":    true,
		"THRESHOLD": true,
	}
	if !allowedEvents[reg.Event] {
		writeJSONError(w, http.StatusBadRequest, "invalid event type")
		return
	}

	// Extra validation for THRESHOLD events
	if reg.Event == "THRESHOLD" {
		if reg.Threshold == nil {
			writeJSONError(w, http.StatusBadRequest, "threshold object is required for THRESHOLD event")
			return
		}

		reg.Threshold.Field = strings.TrimSpace(strings.ToLower(reg.Threshold.Field))
		reg.Threshold.Operator = strings.TrimSpace(reg.Threshold.Operator)

		allowedFields := map[string]bool{
			"pm25":          true,
			"pm10":          true,
			"temperature":   true,
			"precipitation": true,
		}
		if !allowedFields[reg.Threshold.Field] {
			writeJSONError(w, http.StatusBadRequest, "invalid threshold.field")
			return
		}

		allowedOperators := map[string]bool{
			">":  true,
			"<":  true,
			">=": true, // Advanced task: support >= and <=
			"<=": true,
		}
		if !allowedOperators[reg.Threshold.Operator] {
			writeJSONError(w, http.StatusBadRequest, "invalid threshold.operator, must be '>', '<', '>=' or '<='")
			return
		}
	} else {
		// For non-THRESHOLD events, threshold must be nil
		reg.Threshold = nil
	}

	// Generate unique ID
	reg.ID = generateNotificationID()

	// Save to Firestore
	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Println("could not get firestore client:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}
	ctx := database.GetFirebaseContext()

	_, err = client.Collection("notifications").Doc(reg.ID).Set(ctx, reg)
	if err != nil {
		log.Println("error saving notification:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}

	// Respond with the generated ID
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(map[string]string{"id": reg.ID}); err != nil {
		log.Println("error encoding notification response:", err)
	}
}

// handleGetNotificationByID retrieves a single webhook registration by its Firestore document ID.
// Returns 200 OK with the registration, or 404 if not found.
func handleGetNotificationByID(w http.ResponseWriter, _ *http.Request, id string) {
	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Println("could not get firestore client:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}
	ctx := database.GetFirebaseContext()

	// Fetch document from Firestore using the ID as the document key
	doc, err := client.Collection("notifications").Doc(id).Get(ctx)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "notification not found")
		return
	}

	// Decode Firestore document data into struct
	var reg structs.WebhookRegistration
	if err := doc.DataTo(&reg); err != nil {
		log.Println("error decoding notification document:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(reg); err != nil {
		log.Println("error encoding notification response:", err)
	}
}

// handleListNotifications retrieves all webhook registrations from Firestore.
// Returns 200 OK with a JSON array (empty array if none exist).
func handleListNotifications(w http.ResponseWriter, _ *http.Request) {
	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Println("could not get firestore client:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}
	ctx := database.GetFirebaseContext()

	iter := client.Collection("notifications").Documents(ctx)
	defer iter.Stop()

	var result []structs.WebhookRegistration

	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			log.Println("error iterating notifications:", err)
			writeJSONError(w, http.StatusInternalServerError, "database error")
			return
		}

		var reg structs.WebhookRegistration
		if err := doc.DataTo(&reg); err != nil {
			log.Println("error decoding notification document:", err)
			continue
		}
		result = append(result, reg)
	}

	// Return empty array instead of null when there are no registrations
	if result == nil {
		result = []structs.WebhookRegistration{}
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		log.Println("error encoding notifications list:", err)
	}
}

// handleDeleteNotificationByID deletes a webhook registration by its Firestore document ID.
// Returns 204 No Content on success, or 404 if not found.
func handleDeleteNotificationByID(w http.ResponseWriter, _ *http.Request, id string) {
	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Println("could not get firestore client:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}
	ctx := database.GetFirebaseContext()

	// Check if document exists before deleting
	_, err = client.Collection("notifications").Doc(id).Get(ctx)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "notification not found")
		return
	}

	// Delete the document
	_, err = client.Collection("notifications").Doc(id).Delete(ctx)
	if err != nil {
		log.Println("error deleting notification:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}

	// 204 No Content – empty body
	w.WriteHeader(http.StatusNoContent)
}
