# Usage Guide - Agentic Volatility System

## Getting Started

### First Time Setup

1. **Configure your environment:**
   ```bash
   make setup
   # or manually:
   cp .env.example .env
   ```

2. **Edit `.env` with your OANDA credentials:**
   ```bash
   OANDA_API_KEY=your_actual_api_key
   OANDA_ACCOUNT_ID=your_actual_account_id
   OANDA_LIVE=false  # Use 'true' for live trading (be careful!)
   ```

3. **Build and run:**
   ```bash
   make run
   # or
   ./run.sh
   # or
   go run main.go
   ```

## Running the System

### Option 1: Using Make (Recommended)
```bash
make run          # Build and run
make build        # Just build
make start        # Run existing binary
```

### Option 2: Using Shell Script
```bash
./run.sh          # Validates config and runs
```

### Option 3: Direct Go Command
```bash
go run main.go    # Run without building binary
```

## Understanding the Output

### Startup Banner
```
╔════════════════════════════════════════════════════════════════╗
║        🤖 PURE GO AGENTIC VOLATILITY SYSTEM (OANDA)           ║
╠════════════════════════════════════════════════════════════════╣
║ Instruments:  USD_JPY, EUR_USD, GBP_USD                       ║
║ Interval:     1s                                               ║
║ Architecture: 4 concurrent agents + channels                  ║
╚════════════════════════════════════════════════════════════════╝
```

### Agent Logs
```
[TickAgent] Starting...
[TickAgent] Connected to OANDA stream
[CandleAgent] Starting with 1s interval...
[CandleAgent] Candle: USD_JPY O:149.234 H:149.289 L:149.201 C:149.267 Vol:142 Spread:0.00012
[VolatilityAgent] Starting with threshold=1.50, window=30...
[NotifyAgent] Starting...
```

### Volatility Alert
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

## Customizing the System

### Changing Monitored Instruments

Edit `main.go`:
```go
instruments := []string{"USD_JPY", "EUR_USD", "GBP_USD", "AUD_USD"}
```

Available instruments include:
- Major pairs: EUR_USD, GBP_USD, USD_JPY, USD_CHF
- Minor pairs: EUR_GBP, EUR_JPY, GBP_JPY
- Exotics: USD_TRY, USD_ZAR, etc.

### Adjusting Candle Interval

Edit `main.go`:
```go
// For faster updates (sub-second)
candleInterval := 500 * time.Millisecond

// For slower updates (multi-second)
candleInterval := 5 * time.Second
```

### Tuning Volatility Detection

Edit `main.go`:
```go
volatilityConfig := agents.VolatilityConfig{
    WindowSize:       30,    // More candles = smoother, less sensitive
    Threshold:        1.5,   // Higher = fewer alerts, lower = more alerts
    ATRWeight:        0.5,   // Importance of price range
    SpreadZWeight:    0.3,   // Importance of spread changes
    TickVolumeWeight: 0.2,   // Importance of activity level
}
```

**Sensitivity Presets:**

**High Sensitivity (More Alerts):**
```go
WindowSize:  20
Threshold:   1.0
```

**Medium Sensitivity (Default):**
```go
WindowSize:  30
Threshold:   1.5
```

**Low Sensitivity (Fewer Alerts):**
```go
WindowSize:  50
Threshold:   2.5
```

### Enabling/Disabling File Logging

Edit `main.go`:
```go
enableFileLogging := true   // Creates volatility_events_*.log
enableFileLogging := false  // Console only
```

## Understanding Metrics

### ATR (Average True Range)
- Measures average price movement
- Normalized as percentage of current price
- Higher = more volatile

### Spread Z-Score
- Statistical measure of bid-ask spread deviation
- Positive = wider than average
- Negative = tighter than average

### Tick Volume Z-Score
- Measures trading activity level
- Positive = more active than average
- Negative = less active than average

### Range Z-Score
- Measures candle high-low range deviation
- Positive = larger moves than average
- Negative = smaller moves than average

### Composite Score
Weighted combination of all metrics. When it exceeds the threshold, an alert is triggered.

## Trading Sessions

The system automatically detects trading sessions:

- **Tokyo:** 00:00-09:00 UTC
- **London:** 08:00-17:00 UTC
- **New York:** 13:00-22:00 UTC
- **Overlap:** Multiple sessions active

Volatility often increases during session overlaps.

## Log Files

When file logging is enabled, events are saved to:
```
volatility_events_20240125_143022.log
```

Format:
```
timestamp,symbol,score,metrics,open,high,low,close,volume,spread
```

You can analyze these logs with:
```bash
# Count events per symbol
cut -d',' -f2 volatility_events_*.log | sort | uniq -c

# Find highest scores
sort -t',' -k3 -rn volatility_events_*.log | head -10

# Events in last hour
awk -F',' '$1 > "'$(date -u -v-1H +%Y-%m-%dT%H:%M:%S)'"' volatility_events_*.log
```

## Stopping the System

Press `Ctrl+C` to gracefully shutdown. You'll see:
```
^C
🛑 Shutdown signal received. Stopping agents...
[TickAgent] Shutting down...
[CandleAgent] Shutting down...
[VolatilityAgent] Shutting down...
[NotifyAgent] Shutting down...
✅ System shutdown complete.
```

## Troubleshooting

### "OANDA_API_KEY environment variable is not set"
- Check that `.env` file exists
- Verify the API key is correct
- Ensure no extra spaces in `.env`

### "Stream error: unexpected status code: 401"
- Invalid API key
- Check if using practice key with practice account
- Verify key hasn't expired

### "Stream error: unexpected status code: 404"
- Invalid account ID
- Check account ID matches the API key

### No ticks received
- Check internet connection
- Verify OANDA service status
- Ensure market is open (forex trades 24/5)
- Check instrument names are correct

### Too many/few alerts
- Adjust `Threshold` in volatility config
- Modify `WindowSize` for different sensitivity
- Change weights to emphasize different metrics

### High CPU usage
- Reduce number of instruments
- Increase candle interval
- Reduce tick buffer size

## Best Practices

1. **Start with practice account** - Test thoroughly before live trading
2. **Monitor during active hours** - More data during London/NY sessions
3. **Adjust sensitivity gradually** - Start conservative, tune based on results
4. **Review logs regularly** - Analyze patterns in detected events
5. **Keep API keys secure** - Never commit `.env` to version control
6. **Monitor system resources** - Ensure adequate CPU/memory
7. **Test reconnection** - Verify system recovers from network issues

## Advanced Usage

### Running as Background Service

```bash
# Using nohup
nohup ./volatility-system > system.log 2>&1 &

# Using screen
screen -S volatility
./volatility-system
# Ctrl+A, D to detach

# Using systemd (Linux)
# Create /etc/systemd/system/volatility.service
```

### Piping Output

```bash
# Save all output
./volatility-system 2>&1 | tee full.log

# Filter only alerts
./volatility-system 2>&1 | grep "VOLATILITY SPIKE"

# JSON processing (if you add JSON output)
./volatility-system 2>&1 | jq '.score > 2.0'
```

### Multiple Instances

Run separate instances for different instrument groups:
```bash
# Terminal 1: Majors
# Edit main.go: instruments := []string{"EUR_USD", "GBP_USD", "USD_JPY"}
./volatility-system

# Terminal 2: Crosses
# Edit main.go: instruments := []string{"EUR_JPY", "GBP_JPY", "EUR_GBP"}
./volatility-system
```

## Performance Tips

1. **Buffer sizes** - Increase for high-frequency data
2. **Candle interval** - Longer intervals = less processing
3. **Window size** - Smaller windows = faster calculations
4. **Instruments** - Fewer instruments = lower overhead
5. **Logging** - Disable file logging for maximum performance

## Next Steps

- Read `README_AGENTIC.md` for architecture details
- Explore agent implementations in `agents/`
- Customize metrics in `utils/math.go`
- Add new agents for additional functionality
- Integrate with trading execution systems
