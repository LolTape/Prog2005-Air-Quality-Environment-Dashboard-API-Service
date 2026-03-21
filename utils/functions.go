package utils

import (
	"assignment_1/structs"
	"time"
)

// UpTime Finds ands returns the second since program launched
func UpTime() uint { return uint(time.Since(StartTime).Seconds()) }

// ExtractBaseCurrency extracts the currency code
// Parameters:
//
//	exchangeResp that takes in the exchange response from the Get request
func ExtractBaseCurrency(exchange structs.Exchange) string {
	for code := range exchange.CurrencyInfo {
		return code //returns the first key
	}
	return "" // fallback if map is empty
}
