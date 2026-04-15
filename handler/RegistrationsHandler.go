package handler

import (
	"assignment2/database"
	"assignment2/internal"
	"assignment2/structs"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

const Collection = "registrations"

func generateID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}

func NewRegistration(w http.ResponseWriter, r *http.Request) {

	log.Println("POST /registrations called")

	var reg structs.Registration

	err := json.NewDecoder(r.Body).Decode(&reg)
	if err != nil {
		log.Println("Invalid JSON:", err)
		return
	}

	if reg.Country == "" && reg.IsoCode == "" {
		log.Println("Validation failed: missing country and isoCode")
		return
	}

	id := generateID()
	reg.ID = id
	reg.LastChange = time.Now().Format("20060102 15:04")

	if err := internal.SaveRegistration(r.Context(), reg); err != nil {
		log.Println("Failed to save:", err)
		return
	}

	log.Println("Created registration with ID:", id)

	response := map[string]string{
		"id":         reg.ID,
		"lastChange": reg.LastChange,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func RegistrationsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodPost:
		NewRegistration(w, r)

	case http.MethodGet:
		GetRegistrationHTTP(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func GetRegistration(ctx context.Context, id string) (structs.Registration, error) {

	client, err := database.GetFirebaseClient()
	if err != nil {
		return structs.Registration{}, err
	}

	resp, err := client.Collection(Collection).Doc(id).Get(ctx)
	if err != nil {
		return structs.Registration{}, err
	}

	var reg structs.Registration

	if err := resp.DataTo(&reg); err != nil {
		return structs.Registration{}, err
	}

	return reg, nil
}

func GetRegistrationHTTP(w http.ResponseWriter, r *http.Request) {
	// Extract ID from URL query (or path parameter)
	// Example using query: /registrations?id=123
	log.Println("GET /registrations handler hit")
	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	// Call your internal function
	reg, err := GetRegistration(r.Context(), id)
	if err != nil {
		http.Error(w, "registration not found: "+err.Error(), http.StatusNotFound)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reg)
}
