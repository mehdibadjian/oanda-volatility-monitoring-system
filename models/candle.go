package models

import "time"

// Candle represents aggregated tick data over a time interval
type Candle struct {
	Symbol     string
	Open       float64
	High       float64
	Low        float64
	Close      float64
	SpreadAvg  float64
	TickVolume int
	StartTime  time.Time
	EndTime    time.Time
}

// Range returns the high-low range of the candle
func (c *Candle) Range() float64 {
	return c.High - c.Low
}

// Body returns the absolute value of close - open
func (c *Candle) Body() float64 {
	if c.Close > c.Open {
		return c.Close - c.Open
	}
	return c.Open - c.Close
}
