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

// Represents uptime of service and status of APIs
type StatusResponse struct {
	RestCountriesAPI int `json:"countries_api"`
	MeteoAPI         int `json:"meteo_api"`
	OpenaqAPI        int `json:"openaq_api"`
	NominatimAPI     int `json:"nominatim_api"`
	CurrenciesAPI    int `json:"currency_api"`
	//NotificationDB   int    `json:"notification_db"`
	//WebHooks int    `json:"webhooks"`
	Version string `json:"version"`
	Uptime  uint   `json:"uptime"`
}

// InfoResponse represents narrowed down information about a country
type InfoResponse struct {
	Name struct {
		Name string `json:"common"`
	} `json:"name"`
	Continents []string          `json:"continents"`
	Population int               `json:"population"`
	Area       float64           `json:"area"`
	Languages  map[string]string `json:"languages"`
	Borders    []string          `json:"borders"`
	Flag       map[string]string `json:"flags"`
	Capital    []string          `json:"capital"`
}

// Exchange Represents the first initial needed information of base country to be used to construct ExchangeResponse
type Exchange struct {
	Country struct {
		Name string `json:"common"`
	} `json:"name"`
	CurrencyInfo map[string]struct {
		Currency string
	} `json:"currencies"`
	Borders []string `json:"borders"`
	Cca3    string   `json:"cca3"`
}

// ExchangeResponse represents information from base country and exchange rates filtered to bordering countries.
type ExchangeResponse struct {
	Country       string             `json:"country"`
	BaseCurrency  string             `json:"base-currency"`
	ExchangeRates map[string]float64 `json:"exchange-rates"`
}

// ExchangeRates represends all the exchange rates from the base country
type ExchangeRates struct {
	Rates map[string]float64 `json:"rates"`
}

// Registrations represents all the registrations in the firebase database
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

type ThresholdConfig struct {
	Field    string  `json:"field" firestore:"field"`
	Operator string  `json:"operator" firestore:"operator"`
	Value    float64 `json:"value" firestore:"value"`
}

type WebhookRegistration struct {
	ID        string           `json:"id,omitempty" firestore:"id,omitempty"`
	URL       string           `json:"url" firestore:"url"`
	Country   string           `json:"country,omitempty" firestore:"country,omitempty"`
	Event     string           `json:"event" firestore:"event"`
	Threshold *ThresholdConfig `json:"threshold,omitempty" firestore:"threshold,omitempty"`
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
