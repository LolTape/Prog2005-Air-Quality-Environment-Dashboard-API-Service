package handler

import (
	"assignment2/internal"
	"assignment2/structs"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/google/uuid"
)

func generateID() string {
	return uuid.New().String()
}

func NewRegistration(w http.ResponseWriter, r *http.Request) {

	var reg structs.Registrations

	err := json.NewDecoder(r.Body).Decode(&reg)
	if err != nil {
		log.Println("Invalid JSON:", err)
		return
	}

	if reg.Country == "" && reg.IsoCode == "" {
		http.Error(w, "country or isoCode is required", http.StatusBadRequest)
		return
	}

	id := generateID()
	reg.ID = id
	reg.LastChange = time.Now().Format("20060102 15:04")

	if err := internal.SaveRegistration(r.Context(), reg); err != nil {
		log.Println("Failed to save:", err)
		return
	}

	//go internal.DispatchLifecycleEvent(context.Background(), "REGISTER", reg.IsoCode)

	log.Println("Created registration with ID:", id)

	response := map[string]string{
		"id":         reg.ID,
		"lastChange": reg.LastChange,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}
