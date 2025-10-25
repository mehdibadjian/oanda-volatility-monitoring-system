package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/pappi/oanda-go/agents"
	"github.com/pappi/oanda-go/models"
)

func main() {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Configuration
	apiKey := os.Getenv("OANDA_API_KEY")
	if apiKey == "" {
		log.Fatal("OANDA_API_KEY environment variable is not set")
	}

	accountID := os.Getenv("OANDA_ACCOUNT_ID")
	if accountID == "" {
		log.Fatal("OANDA_ACCOUNT_ID environment variable is not set")
	}

	// System configuration
	instruments := []string{"BTC_USD", "EUR_USD", "GBP_USD", "USD_JPY"}
	candleInterval := 1 * time.Second                        // 1-second candles
	enableFileLogging := true                                // Log events to file

	// Display startup banner
	displayBanner(instruments, candleInterval)

	// Create channels for agent communication
	tickChan := make(chan models.Tick, 1000)
	candleChan := make(chan models.Candle, 100)
	alertChan := make(chan models.VolatilityEvent, 10)

	// Create context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start all agents as goroutines
	log.Println("\n🚀 Starting Agentic Volatility System...")

	// 1️⃣ Tick Ingestion Agent
	go agents.TickIngestionAgent(ctx, tickChan, accountID, apiKey, instruments)

	// 2️⃣ Candle Agent
	go agents.CandleAgent(ctx, tickChan, candleChan, candleInterval)

	// 3️⃣ Volatility Agent
	volatilityConfig := agents.DefaultVolatilityConfig()
	go agents.VolatilityAgent(ctx, candleChan, alertChan, volatilityConfig)

	// 4️⃣ Notification Agent
	go agents.NotificationAgent(ctx, alertChan, enableFileLogging)

	log.Println("✅ All agents running. Press Ctrl+C to stop.\n")

	// Wait for shutdown signal
	<-sigChan
	log.Println("\n🛑 Shutdown signal received. Stopping agents...")
	cancel()

	// Give agents time to clean up
	time.Sleep(2 * time.Second)
	log.Println("✅ System shutdown complete.")
}

func displayBanner(instruments []string, interval time.Duration) {
	fmt.Println("\n╔════════════════════════════════════════════════════════════════╗")
	fmt.Println("║                                                                ║")
	fmt.Println("║        🤖 PURE GO AGENTIC VOLATILITY SYSTEM (OANDA)           ║")
	fmt.Println("║                                                                ║")
	fmt.Println("╠════════════════════════════════════════════════════════════════╣")
	fmt.Printf("║ Instruments:  %-45s║\n", formatInstruments(instruments))
	fmt.Printf("║ Interval:     %-45s║\n", interval.String())
	fmt.Println("║ Architecture: 4 concurrent agents + channels                  ║")
	fmt.Println("║               TickIngestion → Candle → Volatility → Notify    ║")
	fmt.Println("╚════════════════════════════════════════════════════════════════╝")
}

func formatInstruments(instruments []string) string {
	result := ""
	for i, inst := range instruments {
		if i > 0 {
			result += ", "
		}
		result += inst
	}
	return result
}
