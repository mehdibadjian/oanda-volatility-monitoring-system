# Available OANDA Instruments

## Cryptocurrencies
- `BTC_USD` - Bitcoin vs US Dollar
- `ETH_USD` - Ethereum vs US Dollar
- `LTC_USD` - Litecoin vs US Dollar
- `BCH_USD` - Bitcoin Cash vs US Dollar

## Major Forex Pairs
- `EUR_USD` - Euro vs US Dollar
- `GBP_USD` - British Pound vs US Dollar
- `USD_JPY` - US Dollar vs Japanese Yen
- `USD_CHF` - US Dollar vs Swiss Franc
- `AUD_USD` - Australian Dollar vs US Dollar
- `USD_CAD` - US Dollar vs Canadian Dollar
- `NZD_USD` - New Zealand Dollar vs US Dollar

## Minor Forex Pairs (Crosses)
- `EUR_GBP` - Euro vs British Pound
- `EUR_JPY` - Euro vs Japanese Yen
- `EUR_CHF` - Euro vs Swiss Franc
- `EUR_AUD` - Euro vs Australian Dollar
- `GBP_JPY` - British Pound vs Japanese Yen
- `GBP_CHF` - British Pound vs Swiss Franc
- `AUD_JPY` - Australian Dollar vs Japanese Yen
- `AUD_NZD` - Australian Dollar vs New Zealand Dollar
- `CAD_JPY` - Canadian Dollar vs Japanese Yen
- `CHF_JPY` - Swiss Franc vs Japanese Yen
- `NZD_JPY` - New Zealand Dollar vs Japanese Yen

## Exotic Pairs
- `USD_TRY` - US Dollar vs Turkish Lira
- `USD_ZAR` - US Dollar vs South African Rand
- `USD_MXN` - US Dollar vs Mexican Peso
- `USD_SGD` - US Dollar vs Singapore Dollar
- `USD_HKD` - US Dollar vs Hong Kong Dollar
- `EUR_TRY` - Euro vs Turkish Lira
- `EUR_ZAR` - Euro vs South African Rand

## Metals
- `XAU_USD` - Gold vs US Dollar
- `XAG_USD` - Silver vs US Dollar
- `XPT_USD` - Platinum vs US Dollar
- `XPD_USD` - Palladium vs US Dollar

## Commodities
- `BCO_USD` - Brent Crude Oil
- `WTICO_USD` - West Texas Intermediate Crude Oil
- `NATGAS_USD` - Natural Gas
- `CORN_USD` - Corn
- `WHEAT_USD` - Wheat
- `SOYBN_USD` - Soybeans
- `SUGAR_USD` - Sugar

## Indices
- `SPX500_USD` - S&P 500
- `NAS100_USD` - NASDAQ 100
- `US30_USD` - Dow Jones 30
- `DE30_EUR` - DAX 30
- `UK100_GBP` - FTSE 100
- `JP225_USD` - Nikkei 225
- `AU200_AUD` - ASX 200
- `HK33_HKD` - Hang Seng

## How to Use

Edit `main.go` and modify the instruments array:

```go
// Example: Monitor Bitcoin and major forex pairs
instruments := []string{"BTC_USD", "EUR_USD", "GBP_USD", "USD_JPY"}

// Example: Monitor gold and oil
instruments := []string{"XAU_USD", "WTICO_USD"}

// Example: Monitor stock indices
instruments := []string{"SPX500_USD", "NAS100_USD", "US30_USD"}

// Example: Crypto focus
instruments := []string{"BTC_USD", "ETH_USD", "LTC_USD"}
```

## Notes

- Not all instruments may be available on your account type (practice vs live)
- Some instruments have different trading hours
- Crypto instruments (BTC_USD, ETH_USD, etc.) trade 24/7
- Forex pairs trade 24/5 (closed weekends)
- Commodities and indices have specific market hours
- Check OANDA documentation for current availability: https://developer.oanda.com/

## Recommended Combinations

### High Volatility (Crypto + Majors)
```go
instruments := []string{"BTC_USD", "ETH_USD", "GBP_USD", "USD_JPY"}
```

### Conservative (Major Pairs Only)
```go
instruments := []string{"EUR_USD", "GBP_USD", "USD_JPY", "AUD_USD"}
```

### Commodities Focus
```go
instruments := []string{"XAU_USD", "XAG_USD", "WTICO_USD", "NATGAS_USD"}
```

### Global Markets
```go
instruments := []string{"SPX500_USD", "DE30_EUR", "JP225_USD", "UK100_GBP"}
```
