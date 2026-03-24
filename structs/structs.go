package structs

// Represents uptime of service and status of APIs
type StatusResponse struct {
	RestCountriesAPI int `json:"restcountriesapi"`
	CurrenciesAPI    int `json:"currenciesapi"`
	MeteoAPI         int `json:"meteoapi"`
	OpenaqAPI        int `json:"openaqapi"`
	NominatimAPI     int `json:"nominatimapi"`
	//NotificationDB   int    `json:"notificationdb"`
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
