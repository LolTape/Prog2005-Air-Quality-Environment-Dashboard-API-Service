package structs

type LifecyclePayload struct {
	ID      string `json:"id"`
	Country string `json:"country"`
	Event   string `json:"event"`
	Time    string `json:"time"`
}

type ThresholdConfig struct {
	Field    string  `json:"field" firestore:"field"`
	Operator string  `json:"operator" firestore:"operator"`
	Value    float64 `json:"value" firestore:"value"`
}

type ThresholdDetails struct {
	Field         string  `json:"field"`
	Operator      string  `json:"operator"`
	Threshold     float64 `json:"threshold"`
	MeasuredValue float64 `json:"measuredValue"`
}

type ThresholdPayload struct {
	ID      string           `json:"id"`
	Country string           `json:"country"`
	Event   string           `json:"event"`
	Time    string           `json:"time"`
	Details ThresholdDetails `json:"details"`
}

type WebhookRegistration struct {
	ID        string           `json:"id,omitempty" firestore:"id,omitempty"`
	URL       string           `json:"url" firestore:"url"`
	Country   string           `json:"country,omitempty" firestore:"country,omitempty"`
	Event     string           `json:"event" firestore:"event"`
	Threshold *ThresholdConfig `json:"threshold,omitempty" firestore:"threshold,omitempty"`
}
