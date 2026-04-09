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
type Registrations struct {
	ID         string   `json:"id,omitempty"`
	Country    string   `firestore:"country" json:"country"`
	IsoCode    string   `firestore:"isoCode" json:"isoCode"`
	Features   Features `firestore:"Features" json:"Features"`
	LastChange string   `json:"lastChange,omitempty"`
}

// Features represents all features you can include or disclude in the Registrations request
type Features struct {
	Temperature      bool     `firestore:"temperature" json:"temperature"`
	Precipitation    bool     `firestore:"precipitation" json:"precipitation"`
	AirQuality       bool     `firestore:"airQuality" json:"airQuality"`
	Capital          bool     `firestore:"capital" json:"capital"`
	Coordinates      bool     `firestore:"coordinates" json:"coordinates"`
	Population       bool     `firestore:"population" json:"population"`
	Area             bool     `firestore:"area" json:"area"`
	TargetCurrencies []string `firestore:"targetCurrencies" json:"targetCurrencies"`
}
