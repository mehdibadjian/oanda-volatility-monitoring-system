package agents

import (
	"context"
	"log"
	"time"

	"github.com/pappi/oanda-go/models"
)

// CandleAgent aggregates ticks into candles at regular intervals
func CandleAgent(ctx context.Context, tickChan <-chan models.Tick, candleChan chan<- models.Candle, interval time.Duration) {
	log.Printf("[CandleAgent] Starting with %v interval...", interval)

	// Separate tick buffers per symbol
	ticksBySymbol := make(map[string][]models.Tick)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			log.Println("[CandleAgent] Shutting down...")
			return

		case tick := <-tickChan:
			// Append tick to the appropriate symbol's buffer
			ticksBySymbol[tick.Symbol] = append(ticksBySymbol[tick.Symbol], tick)

		case <-ticker.C:
			// Create candles for each symbol that has ticks
			for symbol, ticks := range ticksBySymbol {
				if len(ticks) == 0 {
					continue
				}

				candle := makeCandle(ticks)
				
				select {
				case candleChan <- candle:
					log.Printf("[CandleAgent] Candle: %s O:%.5f H:%.5f L:%.5f C:%.5f Vol:%d Spread:%.5f",
						candle.Symbol, candle.Open, candle.High, candle.Low, candle.Close,
						candle.TickVolume, candle.SpreadAvg)
				case <-ctx.Done():
					return
				default:
					log.Println("[CandleAgent] Warning: candle channel full")
				}

				// Clear this symbol's ticks
				ticksBySymbol[symbol] = nil
			}
		}
	}
}

func makeCandle(ticks []models.Tick) models.Candle {
	if len(ticks) == 0 {
		return models.Candle{}
	}

	// Use mid prices for OHLC
	open := ticks[0].Mid()
	high := open
	low := open
	close := ticks[len(ticks)-1].Mid()

	var spreadSum float64

	for _, tick := range ticks {
		mid := tick.Mid()
		if mid > high {
			high = mid
		}
		if mid < low {
			low = mid
		}
		spreadSum += tick.Spread()
	}

	return models.Candle{
		Symbol:     ticks[0].Symbol,
		Open:       open,
		High:       high,
		Low:        low,
		Close:      close,
		SpreadAvg:  spreadSum / float64(len(ticks)),
		TickVolume: len(ticks),
		StartTime:  ticks[0].Timestamp,
		EndTime:    ticks[len(ticks)-1].Timestamp,
	}
}
