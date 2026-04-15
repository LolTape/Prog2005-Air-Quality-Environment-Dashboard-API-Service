package utils

import (
	"assignment2/structs"
	"strconv"
	"time"
)

// UpTime returns the seconds since program launch.
func UpTime() uint {
	return uint(time.Since(StartTime).Seconds())
}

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

func GenerateID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}
