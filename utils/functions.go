package utils

import (
	"strconv"
	"time"
)

// UpTime returns the seconds since program launch.
func UpTime() uint {
	return uint(time.Since(StartTime).Seconds())
}

func GenerateID() string {
	return strconv.FormatInt(time.Now().UnixNano(), 10)
}
