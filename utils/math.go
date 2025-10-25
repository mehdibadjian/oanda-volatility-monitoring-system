package utils

import (
	"math"

	"github.com/pappi/oanda-go/models"
)

// AvgTrueRange calculates the Average True Range for a window of candles
func AvgTrueRange(candles []models.Candle) float64 {
	if len(candles) == 0 {
		return 0
	}

	var sum float64
	for i, c := range candles {
		tr := c.Range()
		if i > 0 {
			// True range considers previous close
			prevClose := candles[i-1].Close
			highLow := c.High - c.Low
			highClose := math.Abs(c.High - prevClose)
			lowClose := math.Abs(c.Low - prevClose)
			tr = math.Max(highLow, math.Max(highClose, lowClose))
		}
		sum += tr
	}
	return sum / float64(len(candles))
}

// Mean calculates the average of a slice of float64 values
func Mean(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var sum float64
	for _, v := range values {
		sum += v
	}
	return sum / float64(len(values))
}

// StdDev calculates the standard deviation of a slice of float64 values
func StdDev(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	mean := Mean(values)
	var sumSquares float64
	for _, v := range values {
		diff := v - mean
		sumSquares += diff * diff
	}
	return math.Sqrt(sumSquares / float64(len(values)))
}

// ZScore calculates the z-score for a value given a dataset
func ZScore(value float64, values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	mean := Mean(values)
	stdDev := StdDev(values)
	if stdDev == 0 {
		return 0
	}
	return (value - mean) / stdDev
}

// ZScoreFromCandles extracts values from candles using a selector function and calculates z-score
func ZScoreFromCandles(candles []models.Candle, selector func(models.Candle) float64) float64 {
	if len(candles) == 0 {
		return 0
	}
	
	values := make([]float64, len(candles))
	for i, c := range candles {
		values[i] = selector(c)
	}
	
	// Z-score of the most recent value
	lastValue := values[len(values)-1]
	return ZScore(lastValue, values)
}

// NormalizedATR returns ATR normalized by the current price
func NormalizedATR(candles []models.Candle) float64 {
	if len(candles) == 0 {
		return 0
	}
	atr := AvgTrueRange(candles)
	lastClose := candles[len(candles)-1].Close
	if lastClose == 0 {
		return 0
	}
	return (atr / lastClose) * 100 // Return as percentage
}
