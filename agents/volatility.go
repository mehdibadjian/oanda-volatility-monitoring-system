package agents

import (
	"context"
	"fmt"
	"log"

	"github.com/pappi/oanda-go/models"
	"github.com/pappi/oanda-go/utils"
)

// VolatilityConfig holds configuration for the volatility detection
type VolatilityConfig struct {
	WindowSize      int     // Number of candles to keep in rolling window
	Threshold       float64 // Minimum score to trigger an alert
	ATRWeight       float64 // Weight for ATR component
	SpreadZWeight   float64 // Weight for spread z-score
	TickVolumeWeight float64 // Weight for tick volume z-score
}

// DefaultVolatilityConfig returns sensible defaults
func DefaultVolatilityConfig() VolatilityConfig {
	return VolatilityConfig{
		WindowSize:       30,
		Threshold:        1.5,
		ATRWeight:        0.5,
		SpreadZWeight:    0.3,
		TickVolumeWeight: 0.2,
	}
}

// VolatilityAgent analyzes candles and detects high-movement events
func VolatilityAgent(ctx context.Context, candleChan <-chan models.Candle, alertChan chan<- models.VolatilityEvent, config VolatilityConfig) {
	log.Printf("[VolatilityAgent] Starting with threshold=%.2f, window=%d...", config.Threshold, config.WindowSize)

	var window []models.Candle

	for {
		select {
		case <-ctx.Done():
			log.Println("[VolatilityAgent] Shutting down...")
			return

		case candle := <-candleChan:
			// Add to rolling window
			window = append(window, candle)
			if len(window) > config.WindowSize {
				window = window[1:]
			}

			// Need minimum candles for statistical analysis
			if len(window) < 5 {
				continue
			}

			// Calculate volatility metrics
			score, reason := calculateVolatilityScore(window, config)

			// Check if threshold exceeded
			if score > config.Threshold {
				event := models.VolatilityEvent{
					Symbol:    candle.Symbol,
					Score:     score,
					Reason:    reason,
					Timestamp: candle.EndTime,
					Candle:    &candle,
				}

				select {
				case alertChan <- event:
					log.Printf("[VolatilityAgent] ⚡ ALERT: %s score=%.2f (%s)",
						candle.Symbol, score, reason)
				case <-ctx.Done():
					return
				default:
					log.Println("[VolatilityAgent] Warning: alert channel full")
				}
			}
		}
	}
}

func calculateVolatilityScore(window []models.Candle, config VolatilityConfig) (float64, string) {
	// Calculate normalized ATR (as percentage of price)
	atr := utils.NormalizedATR(window)

	// Calculate z-score for spread
	spreadZ := utils.ZScoreFromCandles(window, func(c models.Candle) float64 {
		return c.SpreadAvg
	})

	// Calculate z-score for tick volume
	tickVolumeZ := utils.ZScoreFromCandles(window, func(c models.Candle) float64 {
		return float64(c.TickVolume)
	})

	// Calculate z-score for candle range
	rangeZ := utils.ZScoreFromCandles(window, func(c models.Candle) float64 {
		return c.Range()
	})

	// Composite score with configurable weights
	score := config.ATRWeight*atr +
		config.SpreadZWeight*spreadZ +
		config.TickVolumeWeight*tickVolumeZ +
		0.3*rangeZ // Additional weight for range z-score

	reason := fmt.Sprintf("ATR:%.4f%% SpreadZ:%.2f VolZ:%.2f RangeZ:%.2f",
		atr, spreadZ, tickVolumeZ, rangeZ)

	return score, reason
}
