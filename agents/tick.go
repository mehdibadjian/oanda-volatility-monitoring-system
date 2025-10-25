package agents

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/pappi/oanda-go/models"
	"github.com/pappi/oanda-go/utils"
)

// TickIngestionAgent connects to OANDA streaming API and sends ticks to the channel
func TickIngestionAgent(ctx context.Context, tickChan chan<- models.Tick, accountID, token string, instruments []string) {
	log.Println("[TickAgent] Starting...")

	// Build instruments parameter
	instrumentsParam := instruments[0]
	for i := 1; i < len(instruments); i++ {
		instrumentsParam += "," + instruments[i]
	}

	url := fmt.Sprintf("https://stream-fxpractice.oanda.com/v3/accounts/%s/pricing/stream?instruments=%s",
		accountID, instrumentsParam)

	log.Printf("[TickAgent] Connecting to: %s", url)
	log.Printf("[TickAgent] Instruments: %s", instrumentsParam)

	for {
		select {
		case <-ctx.Done():
			log.Println("[TickAgent] Shutting down...")
			return
		default:
			if err := streamTicks(ctx, url, token, tickChan); err != nil {
				log.Printf("[TickAgent] ❌ Stream error: %v", err)
				log.Printf("[TickAgent] Reconnecting in 5s...")
				time.Sleep(5 * time.Second)
			}
		}
	}
}

func streamTicks(ctx context.Context, url, token string, tickChan chan<- models.Tick) error {
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept-Encoding", "gzip, deflate")

	client := &http.Client{
		Timeout: 0, // No timeout for streaming
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Read error body for more details
		var errorBody []byte
		errorBody, _ = bufio.NewReader(resp.Body).Peek(500)
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(errorBody))
	}

	log.Println("[TickAgent] Connected to OANDA stream")

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024) // Increase buffer size

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return nil
		default:
		}

		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		var msg map[string]interface{}
		if err := json.Unmarshal(line, &msg); err != nil {
			log.Printf("[TickAgent] JSON parse error: %v", err)
			continue
		}

		msgType, ok := msg["type"].(string)
		if !ok {
			continue
		}

		if msgType == "PRICE" {
			tick, err := parsePriceTick(msg)
			if err != nil {
				log.Printf("[TickAgent] Parse tick error: %v", err)
				continue
			}

			select {
			case tickChan <- tick:
			case <-ctx.Done():
				return nil
			default:
				// Channel full, skip tick
				log.Println("[TickAgent] Warning: tick channel full, dropping tick")
			}
		} else if msgType == "HEARTBEAT" {
			// Heartbeat received, connection is alive
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("scanner error: %w", err)
	}

	return fmt.Errorf("stream ended unexpectedly")
}

func parsePriceTick(msg map[string]interface{}) (models.Tick, error) {
	instrument, ok := msg["instrument"].(string)
	if !ok {
		return models.Tick{}, fmt.Errorf("missing instrument")
	}

	timeStr, ok := msg["time"].(string)
	if !ok {
		return models.Tick{}, fmt.Errorf("missing time")
	}

	timestamp, err := utils.ParseOANDATime(timeStr)
	if err != nil {
		return models.Tick{}, fmt.Errorf("parsing time: %w", err)
	}

	// Parse bids array
	bids, ok := msg["bids"].([]interface{})
	if !ok || len(bids) == 0 {
		return models.Tick{}, fmt.Errorf("missing bids")
	}

	bidMap, ok := bids[0].(map[string]interface{})
	if !ok {
		return models.Tick{}, fmt.Errorf("invalid bid format")
	}

	bidStr, ok := bidMap["price"].(string)
	if !ok {
		return models.Tick{}, fmt.Errorf("missing bid price")
	}

	bid, err := strconv.ParseFloat(bidStr, 64)
	if err != nil {
		return models.Tick{}, fmt.Errorf("parsing bid: %w", err)
	}

	// Parse asks array
	asks, ok := msg["asks"].([]interface{})
	if !ok || len(asks) == 0 {
		return models.Tick{}, fmt.Errorf("missing asks")
	}

	askMap, ok := asks[0].(map[string]interface{})
	if !ok {
		return models.Tick{}, fmt.Errorf("invalid ask format")
	}

	askStr, ok := askMap["price"].(string)
	if !ok {
		return models.Tick{}, fmt.Errorf("missing ask price")
	}

	ask, err := strconv.ParseFloat(askStr, 64)
	if err != nil {
		return models.Tick{}, fmt.Errorf("parsing ask: %w", err)
	}

	return models.Tick{
		Symbol:    instrument,
		Bid:       bid,
		Ask:       ask,
		Timestamp: timestamp,
	}, nil
}
