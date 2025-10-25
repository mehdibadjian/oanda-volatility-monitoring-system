# ⚡ Quick Start - 60 Seconds to Running

## 1️⃣ Configure (30 seconds)

```bash
# Copy template
cp .env.example .env

# Edit with your credentials
nano .env  # or vim, code, etc.
```

Set these values:
```bash
OANDA_API_KEY=your_actual_api_key_from_oanda
OANDA_ACCOUNT_ID=your_actual_account_id
OANDA_LIVE=false
```

## 2️⃣ Run (30 seconds)

```bash
# Option A: Using Make
make run

# Option B: Using Shell Script
./run.sh

# Option C: Direct Go
go run main.go
```

## 3️⃣ Watch the Magic ✨

You'll see:
- ✅ System startup banner
- 📊 Real-time candle formation
- ⚡ Volatility spike alerts (when detected)

## 🛑 Stop

Press `Ctrl+C` for graceful shutdown.

---

## Common Commands

```bash
make build      # Build binary
make run        # Build and run
make clean      # Remove artifacts
make help       # Show all commands
```

## Customize

Edit `main.go` to change:
- **Instruments:** `[]string{"USD_JPY", "EUR_USD", ...}`
- **Interval:** `1 * time.Second`
- **Sensitivity:** `Threshold: 1.5`

## Get Help

- Full docs: `README_AGENTIC.md`
- Usage guide: `USAGE.md`
- OANDA API: https://developer.oanda.com/

---

**That's it! You're now running an autonomous volatility detection system. 🚀**
