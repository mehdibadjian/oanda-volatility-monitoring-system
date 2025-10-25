package models

import "time"

// VolatilityEvent represents a detected high-movement event
type VolatilityEvent struct {
	Symbol    string
	Score     float64
	Reason    string
	Timestamp time.Time
	Candle    *Candle // Reference to the candle that triggered the event
}
