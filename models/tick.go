package models

import "time"

// Tick represents a single price update from the OANDA stream
type Tick struct {
	Symbol    string
	Bid       float64
	Ask       float64
	Timestamp time.Time
}

// Spread returns the bid-ask spread
func (t *Tick) Spread() float64 {
	return t.Ask - t.Bid
}

// Mid returns the mid-point price
func (t *Tick) Mid() float64 {
	return (t.Bid + t.Ask) / 2.0
}
