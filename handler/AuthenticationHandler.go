package handler

import (
	"assignment2/database"
	"assignment2/structs"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"time"

	"cloud.google.com/go/firestore"
)

// generateAPIKey creates a key in the format "sk-envdash-<16 random hex chars>"
func generateAPIKey() string {
	bytes := make([]byte, 8)
	_, _ = rand.Read(bytes)
	return fmt.Sprintf("sk-envdash-%s", hex.EncodeToString(bytes))
}

// AuthenticationHandler is the entry point for all /auth/ requests.
// Routes based on whether a key is present in the URL path and the HTTP method used.
func AuthenticationHandler(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, AUTH_PATH)

	if id == "" {
		switch r.Method {
		case http.MethodPost:
			handleRegisterClient(w, r)
		default:
			writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
		}
		return
	}

	// Key present in path: handle single-key operations
	switch r.Method {
	case http.MethodDelete:
		handleRevokeAPIKey(w, r, id)
	default:
		writeJSONError(w, http.StatusMethodNotAllowed, "method not allowed")
	}
}

// handleRegisterClient registers a new client and returns an API key.
// Returns 201 Created with the generated key and timestamp, or 400 if validation fails.
func handleRegisterClient(w http.ResponseWriter, r *http.Request) {
	var req structs.ApiKeyRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSONError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	// Trim and validate input
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)

	if req.Name == "" {
		writeJSONError(w, http.StatusBadRequest, "name is required")
		return
	}
	if req.Email == "" {
		writeJSONError(w, http.StatusBadRequest, "email is required")
		return
	}

	// Build the ApiKey document
	apiKey := structs.ApiKey{
		Key:       generateAPIKey(),
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: time.Now().Format("20060102 15:04"),
		Revoked:   false,
	}

	// Save to Firestore using the key itself as the document ID
	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Println("could not get firestore client:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}
	ctx := database.GetFirebaseContext()

	_, err = client.Collection("apikeys").Doc(apiKey.Key).Set(ctx, apiKey)
	if err != nil {
		log.Println("error saving api key:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}

	// Respond with the key and timestamp
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	resp := map[string]string{
		"key":       apiKey.Key,
		"createdAt": apiKey.CreatedAt,
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Println("error encoding auth response:", err)
	}
}

// handleRevokeAPIKey marks an API key as revoked in Firestore.
// Returns 204 No Content on success, or 404 if the key does not exist.
func handleRevokeAPIKey(w http.ResponseWriter, _ *http.Request, key string) {
	client, err := database.GetFirebaseClient()
	if err != nil {
		log.Println("could not get firestore client:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}
	ctx := database.GetFirebaseContext()

	// Check that the key exists before revoking
	_, err = client.Collection("apikeys").Doc(key).Get(ctx)
	if err != nil {
		writeJSONError(w, http.StatusNotFound, "api key not found")
		return
	}

	// Mark as revoked instead of deleting, so middleware can return 403 vs 401
	_, err = client.Collection("apikeys").Doc(key).Update(ctx, []firestore.Update{
		{Path: "revoked", Value: true},
	})
	if err != nil {
		log.Println("error revoking api key:", err)
		writeJSONError(w, http.StatusInternalServerError, "database error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
