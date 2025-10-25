# 🚀 Agentic Volatility System for OANDA

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![OANDA](https://img.shields.io/badge/Powered_by-OANDA-FF6B00?logo=oanda)](https://developer.oanda.com/)

A high-performance, real-time volatility monitoring system for OANDA's trading platform, built in Go with a modular agent-based architecture. Monitor multiple instruments, detect volatility spikes, and receive real-time alerts.

## 🌟 Features

### Real-time Market Data
- Stream live tick data from OANDA's v20 API
- Support for 100+ currency pairs and cryptocurrencies
- Configurable candle intervals (1s to 1d)
- Multiple concurrent instrument monitoring

### Volatility Detection
- Real-time volatility scoring
- Customizable threshold alerts
- Moving average-based detection
- Configurable lookback windows

### Agent-Based Architecture
- Concurrent processing with Go routines
- Decoupled components via channels
- Graceful shutdown handling
- Extensible design for custom strategies

### Monitoring & Logging
- Real-time console output with color coding
- File-based logging with rotation
- Event tracking for volatility spikes
- Performance metrics collection

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or higher
- OANDA account (demo or live)
- OANDA API key (from account management)
- OANDA Account ID

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/yourusername/oanda-go.git
   cd oanda-go
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

3. **Configure environment**
   ```bash
   cp .env.example .env
   # Edit .env with your OANDA credentials
   ```

4. **Build and run**
   ```bash
   make build
   make start
   ```

## ⚙️ Configuration

### Environment Variables
```env
OANDA_API_KEY=your_api_key_here
OANDA_ACCOUNT_ID=your_account_id_here
OANDA_LIVE=false  # Set to true for live trading
LOG_LEVEL=info    # debug, info, warn, error
```

### Instrument Configuration
Edit `main.go` to customize monitoring:

```go
// Monitor these instruments
instruments := []string{
    "EUR_USD",   // Major forex
    "GBP_USD",   // Cable
    "USD_JPY",   // Safe haven
    "BTC_USD",   // Cryptocurrency
}

// Candle settings
candleInterval := 1 * time.Second

// Volatility detection
volatilityThreshold := 1.5  // % change to trigger alert
windowSize := 30            // Lookback window in candles
```

## 🛠 Usage

### Start the System
```bash
make start
```

### Sample Output
```
🤖 PURE GO AGENTIC VOLATILITY SYSTEM (OANDA)
-------------------------------------------
Instruments:  BTC_USD, EUR_USD, GBP_USD, USD_JPY
Interval:     1s

[CandleAgent] Candle: EUR_USD O:1.0856 H:1.0857 L:1.0855 C:1.0856 Vol:38
[Volatility] EUR_USD score: 0.45 (threshold: 1.50)

⚡ VOLATILITY SPIKE DETECTED
Symbol:    BTC_USD
Score:     2.34
Change:    +3.45%
```

## 📊 Supported Instruments

See [INSTRUMENTS.md](INSTRUMENTS.md) for the complete list of supported currency pairs, cryptocurrencies, and other instruments.

## 🛠 Project Structure

```
.
├── agents/           # Agent implementations
│   ├── candle.go     # Candle aggregation
│   ├── notify.go     # Alert notifications
│   ├── tick.go       # Market data ingestion
│   └── volatility.go # Volatility analysis
├── config/           # Configuration handling
├── models/           # Data models
├── utils/            # Utility functions
├── main.go           # Entry point
├── Makefile          # Build and run commands
└── .env.example      # Example environment config
```

## 📚 Documentation

- [Quick Start Guide](QUICKSTART.md) - Get started in 5 minutes
- [System Architecture](ARCHITECTURE.md) - Technical deep dive
- [Troubleshooting](TROUBLESHOOTING.md) - Common issues and solutions
- [OANDA API Reference](https://developer.oanda.com/) - Official documentation

## 🤝 Contributing

Contributions are welcome! Please read our [Contributing Guidelines](CONTRIBUTING.md) for details on how to submit pull requests, report issues, or suggest improvements.

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

---

<div align="center">
  Made with ❤️ for algorithmic trading
  <br>
  <sub>Disclaimer: Trading financial instruments carries risk. Use at your own risk.</sub>
</div>
