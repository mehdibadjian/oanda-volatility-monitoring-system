# System Architecture

## High-Level Overview

```
┌─────────────────────────────────────────────────────────────────┐
│                         MAIN PROCESS                            │
│                                                                 │
│  ┌──────────────┐    ┌──────────────┐    ┌──────────────┐     │
│  │   Context    │    │   Channels   │    │   Signals    │     │
│  │  Management  │    │   (Buffers)  │    │   (Ctrl+C)   │     │
│  └──────────────┘    └──────────────┘    └──────────────┘     │
└─────────────────────────────────────────────────────────────────┘
                               │
                               ▼
┌─────────────────────────────────────────────────────────────────┐
│                      AGENT LAYER (Goroutines)                   │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌────────────────────────────────────────────────────────┐    │
│  │ 1️⃣ TickIngestionAgent                                  │    │
│  │ ┌──────────────────────────────────────────────────┐   │    │
│  │ │ • HTTP Streaming to OANDA                        │   │    │
│  │ │ • Parse JSON price updates                       │   │    │
│  │ │ • Handle heartbeats & reconnects                 │   │    │
│  │ │ • Extract bid/ask/timestamp                      │   │    │
│  │ └──────────────────────────────────────────────────┘   │    │
│  │                        │                                │    │
│  │                        ▼ Tick objects                   │    │
│  │                   tickChan (1000)                       │    │
│  └────────────────────────────────────────────────────────┘    │
│                               │                                 │
│                               ▼                                 │
│  ┌────────────────────────────────────────────────────────┐    │
│  │ 2️⃣ CandleAgent                                         │    │
│  │ ┌──────────────────────────────────────────────────┐   │    │
│  │ │ • Accumulate ticks in time windows               │   │    │
│  │ │ • Calculate OHLC from mid prices                 │   │    │
│  │ │ • Compute average spread                         │   │    │
│  │ │ • Track tick volume                              │   │    │
│  │ │ • Emit every N seconds                           │   │    │
│  │ └──────────────────────────────────────────────────┘   │    │
│  │                        │                                │    │
│  │                        ▼ Candle objects                 │    │
│  │                  candleChan (100)                       │    │
│  └────────────────────────────────────────────────────────┘    │
│                               │                                 │
│                               ▼                                 │
│  ┌────────────────────────────────────────────────────────┐    │
│  │ 3️⃣ VolatilityAgent                                     │    │
│  │ ┌──────────────────────────────────────────────────┐   │    │
│  │ │ • Maintain rolling window (30 candles)           │   │    │
│  │ │ • Calculate ATR (normalized)                     │   │    │
│  │ │ • Compute z-scores (spread, volume, range)       │   │    │
│  │ │ • Generate composite score                       │   │    │
│  │ │ • Compare against threshold                      │   │    │
│  │ │ • Emit events when threshold exceeded            │   │    │
│  │ └──────────────────────────────────────────────────┘   │    │
│  │                        │                                │    │
│  │                        ▼ VolatilityEvent objects        │    │
│  │                   alertChan (10)                        │    │
│  └────────────────────────────────────────────────────────┘    │
│                               │                                 │
│                               ▼                                 │
│  ┌────────────────────────────────────────────────────────┐    │
│  │ 4️⃣ NotificationAgent                                   │    │
│  │ ┌──────────────────────────────────────────────────┐   │    │
│  │ │ • Format event for display                       │   │    │
│  │ │ • Add session detection                          │   │    │
│  │ │ • Print to terminal (boxed)                      │   │    │
│  │ │ • Optionally log to CSV file                     │   │    │
│  │ └──────────────────────────────────────────────────┘   │    │
│  │                        │                                │    │
│  │                        ▼                                │    │
│  │              Terminal + Log File                        │    │
│  └────────────────────────────────────────────────────────┘    │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

## Data Flow

```
OANDA Stream
     │
     │ HTTP/JSON
     ▼
┌─────────┐
│  Tick   │ → {Symbol, Bid, Ask, Timestamp}
└─────────┘
     │
     │ chan Tick (buffered: 1000)
     ▼
┌─────────┐
│ Candle  │ → {OHLC, SpreadAvg, TickVolume, Times}
└─────────┘
     │
     │ chan Candle (buffered: 100)
     ▼
┌──────────────┐
│ Volatility   │ → {Symbol, Score, Reason, Timestamp}
│   Analysis   │
└──────────────┘
     │
     │ chan VolatilityEvent (buffered: 10)
     ▼
┌──────────────┐
│ Notification │ → Terminal Display + Optional File
└──────────────┘
```

## Concurrency Model

### Goroutines (Agents)
- Each agent runs in its own goroutine
- Fully independent, no shared state
- Communication only via channels
- Context-based lifecycle management

### Channels (Communication)
- **tickChan**: Tick stream from OANDA
  - Buffer: 1000 (handle bursts)
  - Type: `models.Tick`
  
- **candleChan**: Aggregated candles
  - Buffer: 100 (smooth flow)
  - Type: `models.Candle`
  
- **alertChan**: Volatility events
  - Buffer: 10 (low frequency)
  - Type: `models.VolatilityEvent`

### Synchronization
- No mutexes needed (channel-based)
- Context for graceful shutdown
- Signal handling for Ctrl+C

## Component Responsibilities

### Models Layer
```
models/
├── tick.go      → Price point data structure
├── candle.go    → OHLC aggregation structure
└── event.go     → Volatility event structure
```

### Agents Layer
```
agents/
├── tick.go      → OANDA stream connection & parsing
├── candle.go    → Time-based tick aggregation
├── volatility.go → Statistical analysis & detection
└── notify.go    → Output formatting & logging
```

### Utils Layer
```
utils/
├── math.go      → ATR, z-score, mean, stddev
└── time.go      → Time parsing & session detection
```

## State Management

### In-Memory State
- **TickAgent**: Connection state, reconnect logic
- **CandleAgent**: Current tick accumulator
- **VolatilityAgent**: Rolling window of candles (30)
- **NotifyAgent**: Optional file handle

### No Persistent State
- All state is ephemeral
- Restart = fresh start
- Optional file logging for history

## Error Handling

### Agent-Level
- Each agent handles its own errors
- Automatic reconnection (TickAgent)
- Graceful degradation (skip bad data)
- Logging for debugging

### System-Level
- Context cancellation propagates to all agents
- Graceful shutdown on signals
- Clean resource cleanup

## Performance Characteristics

### Throughput
- **Ticks**: ~100-1000/second (depends on market)
- **Candles**: 1/second (configurable)
- **Alerts**: Variable (0-10/minute typical)

### Latency
- **Tick → Candle**: <1ms (in-memory)
- **Candle → Analysis**: <1ms (statistical calc)
- **Analysis → Alert**: <1ms (threshold check)
- **Total**: <10ms (tick to alert)

### Memory
- **Tick buffer**: ~80KB (1000 ticks × 80 bytes)
- **Candle buffer**: ~10KB (100 candles × 100 bytes)
- **Rolling window**: ~3KB (30 candles)
- **Total**: <1MB typical

### CPU
- **Minimal**: Mostly I/O bound
- **Spikes**: During statistical calculations
- **Scalable**: Add more instruments linearly

## Extension Points

### Adding New Agents

```go
func MyAgent(ctx context.Context, 
             inputChan <-chan InputType,
             outputChan chan<- OutputType) {
    for {
        select {
        case <-ctx.Done():
            return
        case data := <-inputChan:
            result := process(data)
            outputChan <- result
        }
    }
}
```

### Adding New Metrics

1. Add calculation to `utils/math.go`
2. Update `VolatilityAgent` scoring
3. Adjust weights in config

### Adding New Outputs

1. Create new agent (e.g., `TelegramAgent`)
2. Subscribe to `alertChan`
3. Format and send to destination

## Design Principles

1. **Single Responsibility**: Each agent does one thing
2. **Loose Coupling**: Agents only know about channels
3. **High Cohesion**: Related logic stays together
4. **Fail Fast**: Errors logged, system continues
5. **Observable**: Rich logging at each stage
6. **Testable**: Pure functions, mockable channels

## Deployment Topology

```
┌─────────────────────────────────────────┐
│         Single Machine                  │
│  ┌───────────────────────────────────┐  │
│  │   volatility-system (binary)      │  │
│  │                                   │  │
│  │   ┌─────────────────────────┐    │  │
│  │   │  All 4 agents           │    │  │
│  │   │  (goroutines)           │    │  │
│  │   └─────────────────────────┘    │  │
│  │                                   │  │
│  │   ┌─────────────────────────┐    │  │
│  │   │  Channels (in-memory)   │    │  │
│  │   └─────────────────────────┘    │  │
│  └───────────────────────────────────┘  │
│                                         │
│  Resources:                             │
│  • CPU: 1-2 cores                       │
│  • RAM: <100MB                          │
│  • Network: Outbound HTTPS              │
│  • Disk: Optional logs                  │
└─────────────────────────────────────────┘
```

## Future Architecture (Phase 2)

Potential enhancements:

1. **Multi-Process**: Separate agents into services
2. **Message Queue**: Replace channels with Redis/NATS
3. **Persistence**: Add database for historical analysis
4. **Clustering**: Run multiple instances with load balancing
5. **Web UI**: Add WebSocket server for browser dashboard
6. **ML Pipeline**: Add prediction agent with trained models

---

**Current design prioritizes simplicity, performance, and maintainability.**
