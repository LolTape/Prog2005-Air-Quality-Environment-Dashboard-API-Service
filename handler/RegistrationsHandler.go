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

func RegistrationsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodPost:
		NewRegistration(w, r)

	case http.MethodGet:
		id := r.URL.Query().Get("id")
		if id != "" {
			GetRegistrationHTTP(w, r)
		} else {
			GetAllRegistrationsHTTP(w, r)
		}

	case http.MethodPatch:
		id := r.URL.Query().Get("id")
		if id != "" {
			PatchRegistration(w, r)
		}
	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id != "" {
			DeleteRegistration(w, r)
		}
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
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

func GetAllRegistrationsHTTP(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /registrations (all) called")

	regs, err := GetAllRegistrations(r.Context())
	if err != nil {
		http.Error(w, "failed to fetch registrations: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(regs)
}

func GetAllRegistrations(ctx context.Context) ([]structs.Registration, error) {
	client, err := database.GetFirebaseClient()
	if err != nil {
		return nil, err
	}

	iter := client.Collection(Collection).Documents(ctx)
	defer iter.Stop()

	var registrations []structs.Registration

	for {
		doc, err := iter.Next()
		if err != nil {
			break // stops when no more documents
		}

		var reg structs.Registration
		if err := doc.DataTo(&reg); err != nil {
			return nil, err
		}

		registrations = append(registrations, reg)
	}

	return registrations, nil
}

func PatchRegistration(w http.ResponseWriter, r *http.Request) {
	log.Println("PATCH /registrations called")

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	var patch structs.RegistrationPatch
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	existing, err := GetRegistration(r.Context(), id)
	if err != nil {
		http.Error(w, "registration not found", http.StatusNotFound)
		return
	}

	// Top-level fields
	if patch.Country != nil {
		existing.Country = *patch.Country
	}
	if patch.IsoCode != nil {
		existing.IsoCode = *patch.IsoCode
	}

	// Nested Features
	if patch.Features != nil {
		f := patch.Features

		if f.Temperature != nil {
			existing.Features.Temperature = *f.Temperature
		}
		if f.Precipitation != nil {
			existing.Features.Precipitation = *f.Precipitation
		}
		if f.AirQuality != nil {
			existing.Features.AirQuality = *f.AirQuality
		}
		if f.Capital != nil {
			existing.Features.Capital = *f.Capital
		}
		if f.Coordinates != nil {
			existing.Features.Coordinates = *f.Coordinates
		}
		if f.Population != nil {
			existing.Features.Population = *f.Population
		}
		if f.Area != nil {
			existing.Features.Area = *f.Area
		}
		if f.TargetCurrencies != nil {
			existing.Features.TargetCurrencies = *f.TargetCurrencies
		}
	}

	existing.LastChange = time.Now().Format("20060102 15:04")

	if err := internal.SaveRegistration(r.Context(), existing); err != nil {
		http.Error(w, "failed to update: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func DeleteRegistration(w http.ResponseWriter, r *http.Request) {
	log.Println("DELETE /registrations called")

	id := r.URL.Query().Get("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	client, err := database.GetFirebaseClient()
	if err != nil {
		http.Error(w, "failed to connect to database: "+err.Error(), http.StatusInternalServerError)
		return
	}

	// Optional: check if it exists first (better error handling)
	_, err = client.Collection(Collection).Doc(id).Get(r.Context())
	if err != nil {
		http.Error(w, "registration not found", http.StatusNotFound)
		return
	}

	// Delete document
	_, err = client.Collection(Collection).Doc(id).Delete(r.Context())
	if err != nil {
		http.Error(w, "failed to delete: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Deleted registration:", id)

	// 200 OK with empty body (as required)
	w.WriteHeader(http.StatusOK)
}
