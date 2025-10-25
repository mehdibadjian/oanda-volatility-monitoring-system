# 🤖 Pure Go Agentic Volatility System (OANDA)

An autonomous, concurrent Go system that connects to the OANDA streaming API, analyzes market activity in real-time, detects high-movement events, and acts on them — entirely in-memory, without any external services.

## 🧩 System Philosophy

- **All in one process** - Single binary, no microservices
- **Agents = goroutines** - Lightweight concurrent agents
- **Communication = native Go channels** - Type-safe message passing
- **State = in-memory structs** - No database required
- **Persistence = optional local log files** - CSV/JSON logging
- **Decision-making = pure Go logic** - Rule-based and statistical analysis

## 🧠 Architecture

```
+-----------------------------------------------------+
|                     Main()                          |
|-----------------------------------------------------|
| Agents running concurrently:                        |
|                                                     |
| 1️⃣ TickIngestionAgent  ---> tickChan                |
| 2️⃣ CandleAgent         ---> candleChan              |
| 3️⃣ VolatilityAgent     ---> alertChan               |
| 4️⃣ NotificationAgent   ---> terminal / file         |
|                                                     |
| Channels link them together, no external systems.   |
+-----------------------------------------------------+
```

## 📁 Project Structure

```
oanda-go/
├── main.go              # System orchestration & channel wiring
├── agents/              # Autonomous agent implementations
│   ├── tick.go         # OANDA stream ingestion
│   ├── candle.go       # Tick aggregation into candles
│   ├── volatility.go   # Spike detection & analysis
│   └── notify.go       # Alert display & logging
├── models/              # Data structures
│   ├── tick.go         # Price tick model
│   ├── candle.go       # OHLC candle model
│   └── event.go        # Volatility event model
├── utils/               # Helper functions
│   ├── math.go         # ATR, z-score, statistics
│   └── time.go         # Time parsing & formatting
├── .env                 # Configuration (not in git)
├── .env.example         # Configuration template
└── go.mod               # Dependencies
```

## 🚀 Quick Start

### 1. Prerequisites

- Go 1.21 or higher
- OANDA account (practice or live)
- OANDA API key and account ID

### 2. Setup

```bash
# Clone or navigate to the project
cd oanda-go

# Copy environment template
cp .env.example .env

# Edit .env with your OANDA credentials
# OANDA_API_KEY=your_api_key_here
# OANDA_ACCOUNT_ID=your_account_id_here
# OANDA_LIVE=false
```

### 3. Install Dependencies

```bash
go mod tidy
```

### 4. Run the System

```bash
go run main.go
```

## 🧱 Agent Details

### 1️⃣ TickIngestionAgent

**Purpose:** Connects to OANDA streaming API and emits price ticks

**Features:**
- Direct HTTP streaming connection
- Automatic reconnection on errors
- Parses bid/ask prices in real-time
- Handles heartbeats
- Supports multiple instruments

**Output:** `Tick` objects to `tickChan`

### 2️⃣ CandleAgent

**Purpose:** Aggregates raw ticks into time-based candles

**Features:**
- Configurable interval (default: 1 second)
- Computes OHLC from mid prices
- Calculates average spread
- Tracks tick volume
- Non-blocking channel operations

**Output:** `Candle` objects to `candleChan`

### 3️⃣ VolatilityAgent

**Purpose:** Analyzes candles and detects significant price movements

**Features:**
- Rolling window analysis (default: 30 candles)
- Multiple volatility metrics:
  - **ATR (Average True Range)** - Normalized by price
  - **Spread Z-Score** - Statistical deviation
  - **Tick Volume Z-Score** - Activity level
  - **Range Z-Score** - Price movement
- Composite scoring with configurable weights
- Threshold-based alerting

**Output:** `VolatilityEvent` objects to `alertChan`

### 4️⃣ NotificationAgent

**Purpose:** Displays and logs volatility events

**Features:**
- Formatted terminal output with box drawing
- Session detection (Tokyo/London/NewYork)
- Optional CSV file logging
- Timestamped event records
- Candle details in alerts

**Output:** Console display + optional log file

## 📊 Volatility Detection

The system uses a composite score based on multiple factors:

```go
score = 0.5 * ATR + 0.3 * SpreadZ + 0.2 * TickVolumeZ + 0.3 * RangeZ
```

**Default threshold:** 1.5

When the score exceeds the threshold, an alert is triggered with:
- Symbol and timestamp
- Composite score
- Individual metric values
- OHLC candle data
- Tick volume and spread

## ⚙️ Configuration

Edit `main.go` to customize:

```go
// Instruments to monitor
instruments := []string{"USD_JPY", "EUR_USD", "GBP_USD"}

// Candle interval
candleInterval := 1 * time.Second

// Enable file logging
enableFileLogging := true

// Volatility detection parameters
volatilityConfig := agents.VolatilityConfig{
    WindowSize:       30,    // Rolling window size
    Threshold:        1.5,   // Alert threshold
    ATRWeight:        0.5,   // ATR weight
    SpreadZWeight:    0.3,   // Spread z-score weight
    TickVolumeWeight: 0.2,   // Volume z-score weight
}
```

## 📈 Example Output

```
╔════════════════════════════════════════════════════════════════╗
║ ⚡ VOLATILITY SPIKE DETECTED                                   ║
╠════════════════════════════════════════════════════════════════╣
║ Symbol:    USD_JPY                                             ║
║ Time:      14:23:45.123                                        ║
║ Session:   London                                              ║
║ Score:     2.34                                                ║
║ Metrics:   ATR:0.0234% SpreadZ:1.85 VolZ:2.12 RangeZ:1.94     ║
║ ────────────────────────────────────────────────────────────── ║
║ Candle:    O:149.234 H:149.289 L:149.201 C:149.267            ║
║ Volume:    142 ticks | Spread: 0.00012                         ║
║ Range:     0.00088 (0.0590%)                                   ║
╚════════════════════════════════════════════════════════════════╝
```

## 🛠️ Development

### Adding New Agents

1. Create a new file in `agents/`
2. Implement the agent function with context and channels
3. Wire it into `main.go`

Example:
```go
func MyAgent(ctx context.Context, inputChan <-chan InputType, outputChan chan<- OutputType) {
    for {
        select {
        case <-ctx.Done():
            return
        case data := <-inputChan:
            // Process data
            outputChan <- result
        }
    }
}
```

### Adding New Metrics

1. Add calculation functions to `utils/math.go`
2. Update `VolatilityAgent` to use the new metric
3. Adjust weights in the composite score

## 🔒 Security

- Never commit `.env` file (already in `.gitignore`)
- Use practice account for testing
- Rotate API keys regularly
- Monitor API usage limits

## 📝 Logging

Event logs are saved to: `volatility_events_YYYYMMDD_HHMMSS.log`

Format: `timestamp,symbol,score,metrics,OHLC,volume,spread`

## 🧪 Testing

```bash
# Run with verbose logging
go run main.go 2>&1 | tee system.log

# Test with single instrument
# Edit main.go: instruments := []string{"USD_JPY"}

# Test with different intervals
# Edit main.go: candleInterval := 5 * time.Second
```

## 🚦 Graceful Shutdown

Press `Ctrl+C` to stop the system. All agents will:
1. Receive shutdown signal via context
2. Stop processing new data
3. Clean up resources
4. Exit gracefully

## 🔮 Future Enhancements (Phase 2)

- [ ] Dynamic threshold adjustment based on session
- [ ] Multi-timeframe analysis
- [ ] Telegram bot integration
- [ ] Historical backtesting mode
- [ ] Machine learning-based scoring
- [ ] Trade execution agent
- [ ] Performance metrics dashboard
- [ ] WebSocket UI for real-time monitoring

## 📚 Dependencies

- `github.com/joho/godotenv` - Environment variable management

All other functionality uses Go standard library.

## 📄 License

MIT License - See LICENSE file for details

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📞 Support

For OANDA API documentation: https://developer.oanda.com/

---

**Built with ❤️ using pure Go concurrency primitives**
