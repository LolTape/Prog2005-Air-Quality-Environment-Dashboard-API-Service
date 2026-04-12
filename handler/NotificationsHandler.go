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
)

// errorResponse brukes til å sende JSON-feilmeldinger
type errorResponse struct {
	Error string `json:"error"`
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: msg})
}

// generateID lager en tilfeldig 8-byte hex-streng, f.eks. "kDwvOIcsueiwe"-ish
func generateNotificationID() string {
	bytes := make([]byte, 8)
	_, _ = rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// NotificationsHandler er "entrypoint" for /notifications/
func NotificationsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		handlePostNotification(w, r)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handlePostNotification registrerer en ny webhook i Firestore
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

	// Basic validation of input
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

		if reg.Threshold.Operator != ">" && reg.Threshold.Operator != "<" {
			writeJSONError(w, http.StatusBadRequest, "invalid threshold.operator, must be '>' or '<'")
			return
		}
	} else {
		// For non-THRESHOLD events, ensure threshold is nil
		reg.Threshold = nil
	}

	// Generates ID for the notification registration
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
		log.Println("error saving notification registration:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}

	//  Respond with the ID of the created registration
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	resp := map[string]string{
		"id": reg.ID,
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("error encoding notification response:", err)
	}
}
