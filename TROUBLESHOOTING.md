# Troubleshooting Guide

## System Starts But No Data Received

### Symptom
```
[TickAgent] Starting...
[CandleAgent] Starting with 1s interval...
[VolatilityAgent] Starting with threshold=1.50, window=30...
[NotifyAgent] Starting...
```
But no "Connected to OANDA stream" message appears.

### Likely Causes

#### 1. **BTC_USD Not Available on Practice Accounts**

OANDA practice accounts typically don't support cryptocurrency instruments.

**Solution**: Remove crypto instruments and use forex pairs only:

```go
// In main.go, change from:
instruments := []string{"BTC_USD", "EUR_USD", "GBP_USD", "USD_JPY"}

// To:
instruments := []string{"EUR_USD", "GBP_USD", "USD_JPY"}
```

Then rebuild:
```bash
make build
make start
```

#### 2. **Invalid Instrument Names**

Check that instrument names match OANDA's format exactly (underscore, not dash).

**Correct**: `EUR_USD`, `GBP_USD`, `USD_JPY`  
**Wrong**: `EUR-USD`, `EURUSD`, `eur_usd`

#### 3. **Invalid API Credentials**

Check your `.env` file:
```bash
cat .env
```

Verify:
- `OANDA_API_KEY` is set correctly (no extra spaces)
- `OANDA_ACCOUNT_ID` matches your account
- `OANDA_LIVE=false` for practice account

#### 4. **Network/Firewall Issues**

Test OANDA connectivity:
```bash
curl -H "Authorization: Bearer YOUR_API_KEY" \
  "https://stream-fxpractice.oanda.com/v3/accounts/YOUR_ACCOUNT_ID/pricing/stream?instruments=EUR_USD"
```

Should return streaming JSON data.

#### 5. **Account Type Mismatch**

If `OANDA_LIVE=true` but using practice credentials (or vice versa):

**Practice**: `stream-fxpractice.oanda.com`  
**Live**: `stream-fxtrade.oanda.com`

The code uses practice by default. For live trading, you'd need to modify the URL in `agents/tick.go`.

---

## Common Error Messages

### "HTTP 401: Unauthorized"
- Invalid API key
- Expired token
- Wrong account type (practice key with live URL)

**Fix**: Regenerate API key from OANDA account settings.

### "HTTP 404: Not Found"
- Invalid account ID
- Account doesn't exist

**Fix**: Double-check account ID in `.env`.

### "HTTP 400: Bad Request"
- Invalid instrument name
- Instrument not available on your account

**Fix**: Check instrument names, remove unsupported ones.

### "Stream error: dial tcp: lookup stream-fxpractice.oanda.com: no such host"
- Network connectivity issue
- DNS resolution problem

**Fix**: Check internet connection, try different network.

---

## Debugging Steps

### 1. Enable Verbose Logging

The latest version already includes detailed logging. You should see:
```
[TickAgent] Connecting to: https://stream-fxpractice.oanda.com/...
[TickAgent] Instruments: EUR_USD,GBP_USD,USD_JPY
```

If you see an error, it will show:
```
[TickAgent] ❌ Stream error: HTTP 400: {"errorMessage":"Invalid instrument"}
[TickAgent] Reconnecting in 5s...
```

### 2. Test with Single Instrument

Simplify to one known-good instrument:
```go
instruments := []string{"EUR_USD"}
```

### 3. Test API Key Manually

```bash
# Set your credentials
export OANDA_API_KEY="your_key_here"
export OANDA_ACCOUNT_ID="your_account_id"

# Test connection
curl -H "Authorization: Bearer $OANDA_API_KEY" \
  "https://api-fxpractice.oanda.com/v3/accounts/$OANDA_ACCOUNT_ID" | jq
```

Should return your account details.

### 4. Check Available Instruments

```bash
curl -H "Authorization: Bearer $OANDA_API_KEY" \
  "https://api-fxpractice.oanda.com/v3/accounts/$OANDA_ACCOUNT_ID/instruments" | jq
```

This shows all instruments available on your account.

---

## Recommended Test Configuration

Start with this proven configuration:

```go
// main.go
instruments := []string{"EUR_USD", "GBP_USD", "USD_JPY"}
candleInterval := 1 * time.Second
enableFileLogging := true
```

This uses the most common forex pairs that are available on all account types.

---

## Market Hours

### Forex (24/5)
- Opens: Sunday 5pm ET
- Closes: Friday 5pm ET
- Most active: London (8am-12pm UTC) and New York (1pm-5pm UTC) sessions

### Cryptocurrencies (24/7)
- If supported on your account
- Check with OANDA if BTC_USD, ETH_USD are available

### Commodities/Indices
- Specific market hours
- May not be available on all account types

**If testing outside market hours, you won't receive ticks!**

---

## Still Not Working?

### Check System Status
1. Verify OANDA service status: https://status.oanda.com/
2. Check if market is open (forex trades 24/5, closed weekends)

### Collect Debug Info
```bash
# Run with output capture
./volatility-system 2>&1 | tee debug.log

# Share the first 50 lines
head -50 debug.log
```

### Contact Support
- OANDA API Support: https://developer.oanda.com/
- Check OANDA API documentation for instrument availability

---

## Quick Fix Checklist

- [ ] Remove BTC_USD from instruments (use forex only)
- [ ] Verify `.env` has correct credentials
- [ ] Check market is open (not weekend)
- [ ] Test with single instrument: `EUR_USD`
- [ ] Rebuild: `make build`
- [ ] Run: `make start`
- [ ] Look for "Connected to OANDA stream" message
- [ ] Wait 5-10 seconds for first candle

If you see candles appearing, the system is working! 🎉
