package handler

import (
	"assignment2/internal"
	"assignment2/structs"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"
)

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
