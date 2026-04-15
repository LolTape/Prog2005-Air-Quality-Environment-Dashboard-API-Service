package structs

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

type CountryData struct {
	Name struct {
		Common string `json:"common"`
	} `json:"name"`
	CCA2       string              `json:"cca2"`
	Capital    []string            `json:"capital"`
	LatLng     []float64           `json:"latlng"`
	Population int64               `json:"population"`
	Area       float64             `json:"area"`
	Currencies map[string]struct{} `json:"currencies"` // only need keys
}

type RestCountryResponse []RestCountry

// OpenMeteoResponse for daily forecast
type OpenMeteoResponse struct {
	Daily struct {
		Time             []string  `json:"time"`
		TemperatureMean  []float64 `json:"temperature_2m_mean"`
		PrecipitationSum []float64 `json:"precipitation_sum"`
	} `json:"daily"`
}

// OpenAQLocationResponse for nearby stations
type OpenAQLocationResponse struct {
	Results []struct {
		ID          int `json:"id"`
		Coordinates struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"coordinates"`
		Distance float64 `json:"distance"` // in meters
	} `json:"results"`
}

// OpenAQLatestResponse for measurements
type OpenAQLatestResponse struct {
	Results []struct {
		Measurements []struct {
			Parameter string  `json:"parameter"`
			Value     float64 `json:"value"`
		} `json:"measurements"`
	} `json:"results"`
}

// CurrencyRatesResponse from course currency API
type CurrencyRatesResponse struct {
	Rates map[string]float64 `json:"rates"`
}

// CacheEntry for Firestore caching
type CacheEntry struct {
	Key       string `firestore:"key"`
	Data      string `firestore:"data"`      // JSON string
	ExpiresAt int64  `firestore:"expiresAt"` // Unix timestamp
}
