package handler

import (
	"assignment2/internal"
	"encoding/json"
	"log"
	"net/http"
)

const Collection = "registrations"

func RegistrationsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodPost:
		internal.NewRegistration(w, r)

	case http.MethodGet:
		id := r.URL.Query().Get("id")
		if id != "" {
			GetRegistrationHTTP(w, r)
		} else {
			GetAllRegistrationsHTTP(w, r)
		}

	case http.MethodPatch:
		id := r.URL.Query().Get("id")
		if id == "" {
			http.Error(w, "id is required", http.StatusBadRequest)
			return
		}
		internal.PatchRegistration(w, r)
	case http.MethodDelete:
		id := r.URL.Query().Get("id")
		if id == "" {
			http.Error(w, "id is required", http.StatusBadRequest)
			return
		}
		internal.DeleteRegistration(w, r)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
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
	reg, err := internal.GetRegistration(r.Context(), id)
	if err != nil {
		http.Error(w, "registration not found: "+err.Error(), http.StatusNotFound)
		return
	}

	// Return JSON response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reg)
}

func GetAllRegistrationsHTTP(w http.ResponseWriter, r *http.Request) {
	log.Println("GET /registrations (all) called")

	regs, err := internal.GetAllRegistrations(r.Context())
	if err != nil {
		http.Error(w, "failed to fetch registrations: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(regs)
}
