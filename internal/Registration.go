package internal

import (
	"assignment2/database"
	"assignment2/structs"
	"assignment2/utils"
	"assignment2/webhook"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"
)

const Collection = "registrations"

func SaveRegistration(ctx context.Context, reg structs.Registration) error {
	client, err := database.GetFirebaseClient()
	if err != nil {
		return err
	}

	// Store document with ID as key
	_, err = client.Collection(Collection).Doc(reg.ID).Set(ctx, reg)
	return err
}

func NewRegistration(w http.ResponseWriter, r *http.Request) {

	log.Println("POST /registrations called")

	var reg structs.Registration

	err := json.NewDecoder(r.Body).Decode(&reg)
	if err != nil {
		log.Println("Invalid JSON:", err)
		http.Error(w, "invalid JSON: "+err.Error(), http.StatusBadRequest)
		return
	}

	if reg.Country == "" && reg.IsoCode == "" {
		http.Error(w, "missing country or isoCode", http.StatusBadRequest)
		return
	}

	id := utils.GenerateID()
	reg.ID = id
	reg.LastChange = time.Now().Format("20060102 15:04")

	if err := SaveRegistration(r.Context(), reg); err != nil {
		log.Println("Failed to save:", err)
		http.Error(w, "failed to save registration", http.StatusInternalServerError)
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

	go webhook.TriggerLifecycle("REGISTER", reg.IsoCode)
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
	docSnap, err := client.Collection(Collection).Doc(id).Get(r.Context())
	if err != nil {
		http.Error(w, "registration not found", http.StatusNotFound)
		return
	}

	var existing structs.Registration
	docSnap.DataTo(&existing)

	// Delete document
	_, err = client.Collection(Collection).Doc(id).Delete(r.Context())
	if err != nil {
		http.Error(w, "failed to delete: "+err.Error(), http.StatusInternalServerError)
		return
	}

	log.Println("Deleted registration:", id)

	// 200 OK with empty body (as required)
	w.WriteHeader(http.StatusOK)

	go webhook.TriggerLifecycle("DELETE", existing.IsoCode)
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

	if err := SaveRegistration(r.Context(), existing); err != nil {
		http.Error(w, "failed to update: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)

	go webhook.TriggerLifecycle("CHANGE", existing.IsoCode)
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
