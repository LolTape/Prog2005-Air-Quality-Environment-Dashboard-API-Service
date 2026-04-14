package structs

import (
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

type DashboardResponse struct {
	Country       string            `json:"country"`
	ISOCode       string            `json:"isoCode"`
	Features      DashboardFeatures `json:"features"`
	LastRetrieval string            `json:"lastRetrieval"`
}

type DashboardFeatures struct {
	Temperature      *float64           `json:"temperature,omitempty"`
	Precipitation    *float64           `json:"precipitation,omitempty"`
	AirQuality       *AirQualityData    `json:"airQuality,omitempty"`
	Capital          *string            `json:"capital,omitempty"`
	Coordinates      *Coordinates       `json:"coordinates,omitempty"`
	Population       *int64             `json:"population,omitempty"`
	Area             *float64           `json:"area,omitempty"`
	TargetCurrencies map[string]float64 `json:"targetCurrencies,omitempty"`
}

type AirQualityData struct {
	PM25  float64 `json:"pm25"`
	PM10  float64 `json:"pm10"`
	Level string  `json:"level"`
}

type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
