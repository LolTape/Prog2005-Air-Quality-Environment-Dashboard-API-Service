package structs

import (
	"time"

	"cloud.google.com/go/firestore"
	firebase "firebase.google.com/go"
	"firebase.google.com/go/auth"
)

// FirebaseClient
// Holds the Firebase App and Auth client
type FirebaseClient struct {
	App             *firebase.App
	Auth            *auth.Client
	FirestoreClient *firestore.Client
}

// StatusResponse Represents uptime of service and status of APIs
type StatusResponse struct {
	RestCountriesAPI int    `json:"countries_api"`
	MeteoAPI         int    `json:"meteo_api"`
	OpenaqAPI        int    `json:"openaq_api"`
	NominatimAPI     int    `json:"nominatim_api"`
	CurrenciesAPI    int    `json:"currency_api"`
	NotificationDB   int    `json:"notification_db"`
	WebHooks         int    `json:"webhooks"`
	Version          string `json:"version"`
	Uptime           uint   `json:"uptime"`
}

// Features Registrations represents all the registrations in the firebase database
type Features struct {
	Temperature      bool     `json:"temperature"`
	Precipitation    bool     `json:"precipitation"`
	AirQuality       bool     `json:"airQuality"`
	Capital          bool     `json:"capital"`
	Coordinates      bool     `json:"coordinates"`
	Population       bool     `json:"population"`
	Area             bool     `json:"area"`
	TargetCurrencies []string `json:"targetCurrencies"`
}

type Registration struct {
	ID         string   `json:"id,omitempty"`
	Country    string   `json:"country"`
	IsoCode    string   `json:"isoCode"`
	Features   Features `json:"features"`
	LastChange string   `json:"lastChange,omitempty"`
}

type FeaturesPatch struct {
	Temperature      *bool     `json:"temperature"`
	Precipitation    *bool     `json:"precipitation"`
	AirQuality       *bool     `json:"airQuality"`
	Capital          *bool     `json:"capital"`
	Coordinates      *bool     `json:"coordinates"`
	Population       *bool     `json:"population"`
	Area             *bool     `json:"area"`
	TargetCurrencies *[]string `json:"targetCurrencies"`
}

type RegistrationPatch struct {
	Country  *string        `json:"country"`
	IsoCode  *string        `json:"isoCode"`
	Features *FeaturesPatch `json:"features"`
}

type CacheEntry struct {
	Key       string      `firestore:"key" json:"key"`
	Data      interface{} `firestore:"data" json:"data"`
	CreatedAt time.Time   `firestore:"createdAt" json:"createdAt"`
	ExpiresAt time.Time   `firestore:"expiresAt" json:"expiresAt"`
}

// ApiKeyRequest represents the request body for POST /auth/
type ApiKeyRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// ApiKey represents a registered API key stored in Firestore
type ApiKey struct {
	Key       string `json:"key" firestore:"key"`
	Name      string `json:"name" firestore:"name"`
	Email     string `json:"email" firestore:"email"`
	CreatedAt string `json:"createdAt" firestore:"createdAt"`
	Revoked   bool   `json:"revoked" firestore:"revoked"`
}
