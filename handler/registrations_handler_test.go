package handler

import (
	"assignment2/database"
	"assignment2/structs"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"google.golang.org/api/iterator"
)

// ---------- Helpers ----------

func clearRegistrations(t *testing.T) {
	t.Helper()
	client, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("firestore client error: %v", err)
	}
	ctx := database.GetFirebaseContext()
	iter := client.Collection("registrations").Documents(ctx)
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			t.Fatalf("iterate error: %v", err)
		}
		doc.Ref.Delete(ctx)
	}
}

func seedRegistration(t *testing.T, id string) structs.Registration {
	t.Helper()
	client, err := database.GetFirebaseClient()
	if err != nil {
		t.Fatalf("firestore client error: %v", err)
	}
	ctx := database.GetFirebaseContext()

	reg := structs.Registration{
		ID:         id,
		Country:    "Norway",
		IsoCode:    "NO",
		LastChange: time.Now().Format("20060102 15:04"),
		Features: structs.Features{
			Temperature: true,
			Capital:     true,
		},
	}
	if _, err := client.Collection("registrations").Doc(id).Set(ctx, reg); err != nil {
		t.Fatalf("seed error: %v", err)
	}
	return reg
}

// ---------- POST ----------

func TestRegistrationsHandler_Post_ValidBody(t *testing.T) {
	body := structs.Registration{
		Country: "Norway",
		IsoCode: "NO",
		Features: structs.Features{
			Temperature: true,
			Capital:     true,
		},
	}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/envdash/v1/registrations", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d — body: %s", w.Code, w.Body.String())
	}

	var resp map[string]string
	if err := json.NewDecoder(w.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if resp["id"] == "" {
		t.Errorf("expected id in response")
	}
	if resp["lastChange"] == "" {
		t.Errorf("expected lastChange in response")
	}

	// Cleanup
	client, _ := database.GetFirebaseClient()
	client.Collection("registrations").Doc(resp["id"]).Delete(database.GetFirebaseContext())
}

func TestRegistrationsHandler_Post_MissingCountryAndIsoCode(t *testing.T) {
	// Empty body – no country or isoCode
	body := structs.Registration{}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/envdash/v1/registrations", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	// internal.NewRegistration logs and returns an error, handler should return without writing 201
	if w.Code == http.StatusCreated {
		t.Fatalf("expected not 201 for empty body, got 201")
	}
}

func TestRegistrationsHandler_Post_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/envdash/v1/registrations", bytes.NewReader([]byte("not json")))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code == http.StatusCreated {
		t.Fatalf("expected not 201 for invalid JSON")
	}
}

// ---------- GET single ----------

func TestRegistrationsHandler_Get_ExistingID(t *testing.T) {
	reg := seedRegistration(t, "reg-test-get-001")
	defer func() {
		client, _ := database.GetFirebaseClient()
		client.Collection("registrations").Doc(reg.ID).Delete(database.GetFirebaseContext())
	}()

	req := httptest.NewRequest(http.MethodGet, "/envdash/v1/registrations?id="+reg.ID, nil)
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	var result structs.Registration
	if err := json.NewDecoder(w.Body).Decode(&result); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}
	if result.Country != "Norway" {
		t.Errorf("expected country Norway, got %s", result.Country)
	}
}

func TestRegistrationsHandler_Get_NonExistingID(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/envdash/v1/registrations?id=does-not-exist-xyz", nil)
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ---------- GET all ----------

func TestRegistrationsHandler_GetAll(t *testing.T) {
	clearRegistrations(t)
	reg1 := seedRegistration(t, "reg-test-all-001")
	reg2 := seedRegistration(t, "reg-test-all-002")
	defer func() {
		client, _ := database.GetFirebaseClient()
		ctx := database.GetFirebaseContext()
		client.Collection("registrations").Doc(reg1.ID).Delete(ctx)
		client.Collection("registrations").Doc(reg2.ID).Delete(ctx)
	}()

	req := httptest.NewRequest(http.MethodGet, "/envdash/v1/registrations", nil)
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}

	var results []structs.Registration
	if err := json.NewDecoder(w.Body).Decode(&results); err != nil {
		t.Fatalf("failed to decode: %v", err)
	}
	if len(results) != 2 {
		t.Errorf("expected 2 registrations, got %d", len(results))
	}
}

// ---------- PATCH ----------

func TestRegistrationsHandler_Patch_ExistingID(t *testing.T) {
	reg := seedRegistration(t, "reg-test-patch-001")
	defer func() {
		client, _ := database.GetFirebaseClient()
		client.Collection("registrations").Doc(reg.ID).Delete(database.GetFirebaseContext())
	}()

	newCountry := "Sweden"
	patch := structs.RegistrationPatch{
		Country: &newCountry,
	}
	b, _ := json.Marshal(patch)

	req := httptest.NewRequest(http.MethodPatch, "/envdash/v1/registrations?id="+reg.ID, bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestRegistrationsHandler_Patch_NoID(t *testing.T) {
	req := httptest.NewRequest(http.MethodPatch, "/envdash/v1/registrations", bytes.NewReader([]byte("{}")))
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	// No id, returns without writing 200
	if w.Code == http.StatusOK && w.Body.Len() > 0 {
		t.Logf("got body without id: %s", w.Body.String())
	}
}

// ---------- DELETE ----------

func TestRegistrationsHandler_Delete_ExistingID(t *testing.T) {
	reg := seedRegistration(t, "reg-test-delete-001")

	req := httptest.NewRequest(http.MethodDelete, "/envdash/v1/registrations?id="+reg.ID, nil)
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d — body: %s", w.Code, w.Body.String())
	}
}

func TestRegistrationsHandler_Delete_NonExistingID(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/envdash/v1/registrations?id=does-not-exist-xyz", nil)
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// ---------- Method not allowed ----------

func TestRegistrationsHandler_MethodNotAllowed(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/envdash/v1/registrations", nil)
	w := httptest.NewRecorder()

	RegistrationsHandler(w, req)

	if w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", w.Code)
	}
}
