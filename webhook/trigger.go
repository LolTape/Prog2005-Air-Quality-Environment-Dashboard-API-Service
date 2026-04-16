package webhook

import (
	"assignment2/database"
	"assignment2/structs"
	"bytes"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"google.golang.org/api/iterator"
)

type LifecyclePayload struct {
	ID      string `json:"id"`
	Country string `json:"country"`
	Event   string `json:"event"`
	Time    string `json:"time"`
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

func now() string {
	return time.Now().UTC().Format("20060102 15:04")
}

func postToURL(url string, payload interface{}) {
	body, err := json.Marshal(payload)
	if err != nil {
		log.Println("webhook: marshal error:", err)
		return
	}
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		log.Println("webhook: POST failed to", url, ":", err)
		return
	}
	defer resp.Body.Close()
	log.Printf("webhook: fired to %s → %d", url, resp.StatusCode)
}

func getMatchingRegistrations(event, country string) ([]structs.WebhookRegistration, error) {
	client, err := database.GetFirebaseClient()
	if err != nil {
		return nil, err
	}
	ctx := database.GetFirebaseContext()

	iter := client.Collection("notifications").Where("event", "==", event).Documents(ctx)
	defer iter.Stop()

	var matches []structs.WebhookRegistration
	for {
		doc, err := iter.Next()
		if err == iterator.Done {
			break
		}
		if err != nil {
			return nil, err
		}
		var reg structs.WebhookRegistration
		if err := doc.DataTo(&reg); err != nil {
			continue
		}
		// Empty country in registration = match all countries
		if reg.Country == "" || reg.Country == country {
			matches = append(matches, reg)
		}
	}
	return matches, nil
}

// TriggerLifecycle fires webhooks for REGISTER, CHANGE, DELETE and INVOKE events.
// Call this from RegistrationsHandler and DashboardHandler after the operation succeeds.
func TriggerLifecycle(event, country string) {
	regs, err := getMatchingRegistrations(event, country)
	if err != nil {
		log.Println("webhook: could not fetch registrations:", err)
		return
	}
	for _, reg := range regs {
		payload := LifecyclePayload{
			ID:      reg.ID,
			Country: country,
			Event:   event,
			Time:    now(),
		}
		go postToURL(reg.URL, payload) // fire-and-forget, blokkerer ikke responsen
	}
}

// TriggerThreshold fires webhooks where a measured value crosses a registered threshold.
// Call this from DashboardHandler for each field (pm25, pm10, temperature, precipitation).
func TriggerThreshold(country, field string, measuredValue float64) {
	regs, err := getMatchingRegistrations("THRESHOLD", country)
	if err != nil {
		log.Println("webhook: could not fetch threshold registrations:", err)
		return
	}
	for _, reg := range regs {
		if reg.Threshold == nil || reg.Threshold.Field != field {
			continue
		}
		if !crossesThreshold(reg.Threshold.Operator, measuredValue, reg.Threshold.Value) {
			continue
		}
		payload := ThresholdPayload{
			ID:      reg.ID,
			Country: country,
			Event:   "THRESHOLD",
			Time:    now(),
			Details: ThresholdDetails{
				Field:         field,
				Operator:      reg.Threshold.Operator,
				Threshold:     reg.Threshold.Value,
				MeasuredValue: measuredValue,
			},
		}
		go postToURL(reg.URL, payload)
	}
}

func crossesThreshold(operator string, measured, threshold float64) bool {
	switch operator {
	case ">":
		return measured > threshold
	case "<":
		return measured < threshold
	case ">=": // Advanced task
		return measured >= threshold
	case "<=": // Advanced task
		return measured <= threshold
	default:
		return false
	}
}
