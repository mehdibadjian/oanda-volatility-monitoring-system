package utils

import "time"

// ParseOANDATime parses OANDA's RFC3339 timestamp format
func ParseOANDATime(timeStr string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, timeStr)
}

// FormatTimestamp formats a time for display
func FormatTimestamp(t time.Time) string {
	return t.Format("15:04:05.000")
}

// SessionType returns the trading session for a given time (Tokyo, London, NewYork)
func SessionType(t time.Time) string {
	hour := t.UTC().Hour()
	
	// Tokyo: 00:00-09:00 UTC
	if hour >= 0 && hour < 9 {
		return "Tokyo"
	}
	// London: 08:00-17:00 UTC
	if hour >= 8 && hour < 17 {
		return "London"
	}
	// New York: 13:00-22:00 UTC
	if hour >= 13 && hour < 22 {
		return "NewYork"
	}
	// Overlap or off-hours
	return "Overlap"
}
