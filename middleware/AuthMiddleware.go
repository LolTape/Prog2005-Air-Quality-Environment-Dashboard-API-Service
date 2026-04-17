package middleware

import (
	"assignment2/database"
	"assignment2/structs"
	"context"
	"encoding/json"
	"log"
	"net/http"
)

// errorResponse is used to send structured JSON error messages
type errorResponse struct {
	Error string `json:"error"`
}

func writeJSONError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(errorResponse{Error: msg})
}

// AuthMiddleware validates the X-API-Key header on all protected routes.
// Returns 401 if the header is missing, 403 if the key is invalid or revoked.
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path

		// Public routes that do not require authentication
		if isPublicRoute(r.Method, path) {
			next.ServeHTTP(w, r)
			return
		}

		// Extract the API key from the request header
		key := r.Header.Get("X-API-Key")
		if key == "" {
			writeJSONError(w, http.StatusUnauthorized, "missing X-API-Key header")
			return
		}

		// Look up the key in Firestore
		client, err := database.GetFirebaseClient()
		if err != nil {
			log.Println("middleware: could not get firestore client:", err)
			writeJSONError(w, http.StatusInternalServerError, "database error")
			return
		}
		ctx := context.Background()

		doc, err := client.Collection("apikeys").Doc(key).Get(ctx)
		if err != nil {
			// Key does not exist in Firestore
			writeJSONError(w, http.StatusForbidden, "invalid api key")
			return
		}

		// Decode the stored key document
		var apiKey structs.ApiKey
		if err := doc.DataTo(&apiKey); err != nil {
			log.Println("middleware: error decoding api key document:", err)
			writeJSONError(w, http.StatusInternalServerError, "database error")
			return
		}

		// Key exists but has been revoked
		if apiKey.Revoked {
			writeJSONError(w, http.StatusForbidden, "api key has been revoked")
			return
		}

		// Key is valid – pass the request to the next handler
		next.ServeHTTP(w, r)
	})
}

// isPublicRoute returns true for routes that do not require authentication.
// POST /auth/ is open so clients can register.
// GET /status/ is open for health monitoring.
func isPublicRoute(method, path string) bool {
	if path == "/envdash/v1/auth/" && method == http.MethodPost {
		return true
	}
	if path == "/envdash/v1/status/" && method == http.MethodGet {
		return true
	}
	return false
}
