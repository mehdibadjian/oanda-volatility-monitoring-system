package agents

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/pappi/oanda-go/models"
	"github.com/pappi/oanda-go/utils"
)

// NotificationAgent listens for volatility events and displays/logs them
func NotificationAgent(ctx context.Context, alertChan <-chan models.VolatilityEvent, enableFileLogging bool) {
	log.Println("[NotifyAgent] Starting...")

	var logFile *os.File
	var err error

	if enableFileLogging {
		filename := fmt.Sprintf("volatility_events_%s.log", time.Now().Format("20060102_150405"))
		logFile, err = os.Create(filename)
		if err != nil {
			log.Printf("[NotifyAgent] Failed to create log file: %v", err)
		} else {
			defer logFile.Close()
			log.Printf("[NotifyAgent] Logging events to: %s", filename)
		}
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("[NotifyAgent] Shutting down...")
			return

		case event := <-alertChan:
			displayEvent(event)
			
			if logFile != nil {
				logEventToFile(logFile, event)
			}
		}
	}
}

func displayEvent(event models.VolatilityEvent) {
	// Terminal output with colors and formatting
	timestamp := utils.FormatTimestamp(event.Timestamp)
	session := utils.SessionType(event.Timestamp)
	
	fmt.Printf("\n")
	fmt.Printf("╔════════════════════════════════════════════════════════════════╗\n")
	fmt.Printf("║ ⚡ VOLATILITY SPIKE DETECTED                                   ║\n")
	fmt.Printf("╠════════════════════════════════════════════════════════════════╣\n")
	fmt.Printf("║ Symbol:    %-50s ║\n", event.Symbol)
	fmt.Printf("║ Time:      %-50s ║\n", timestamp)
	fmt.Printf("║ Session:   %-50s ║\n", session)
	fmt.Printf("║ Score:     %-50.2f ║\n", event.Score)
	fmt.Printf("║ Metrics:   %-50s ║\n", event.Reason)
	
	if event.Candle != nil {
		fmt.Printf("║ ────────────────────────────────────────────────────────────── ║\n")
		fmt.Printf("║ Candle:    O:%.5f H:%.5f L:%.5f C:%.5f         ║\n",
			event.Candle.Open, event.Candle.High, event.Candle.Low, event.Candle.Close)
		fmt.Printf("║ Volume:    %-4d ticks | Spread: %.5f                      ║\n",
			event.Candle.TickVolume, event.Candle.SpreadAvg)
		fmt.Printf("║ Range:     %.5f (%.4f%%)                                  ║\n",
			event.Candle.Range(), (event.Candle.Range()/event.Candle.Close)*100)
	}
	
	fmt.Printf("╚════════════════════════════════════════════════════════════════╝\n")
	fmt.Printf("\n")
}

func logEventToFile(file *os.File, event models.VolatilityEvent) {
	timestamp := event.Timestamp.Format(time.RFC3339)
	line := fmt.Sprintf("%s,%s,%.4f,%s", timestamp, event.Symbol, event.Score, event.Reason)
	
	if event.Candle != nil {
		line += fmt.Sprintf(",%.5f,%.5f,%.5f,%.5f,%d,%.5f",
			event.Candle.Open, event.Candle.High, event.Candle.Low, event.Candle.Close,
			event.Candle.TickVolume, event.Candle.SpreadAvg)
	}
	
	line += "\n"
	
	if _, err := file.WriteString(line); err != nil {
		log.Printf("[NotifyAgent] Failed to write to log file: %v", err)
	}
}
