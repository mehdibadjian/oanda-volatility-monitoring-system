package config

import "time"

// SystemConfig holds all system-wide configuration
type SystemConfig struct {
	// OANDA API Configuration
	APIKey    string
	AccountID string
	IsLive    bool

	// Trading Configuration
	Instruments []string
	
	// Candle Configuration
	CandleInterval time.Duration
	
	// Channel Buffer Sizes
	TickBufferSize  int
	CandleBufferSize int
	AlertBufferSize  int
	
	// Logging
	EnableFileLogging bool
	LogDirectory      string
	
	// Volatility Detection
	VolatilityWindowSize int
	VolatilityThreshold  float64
	ATRWeight            float64
	SpreadZWeight        float64
	TickVolumeWeight     float64
}

// DefaultConfig returns a sensible default configuration
func DefaultConfig() SystemConfig {
	return SystemConfig{
		// Instruments
		Instruments: []string{"USD_JPY", "EUR_USD", "GBP_USD"},
		
		// Timing
		CandleInterval: 1 * time.Second,
		
		// Buffer sizes
		TickBufferSize:   1000,
		CandleBufferSize: 100,
		AlertBufferSize:  10,
		
		// Logging
		EnableFileLogging: true,
		LogDirectory:      ".",
		
		// Volatility detection
		VolatilityWindowSize: 30,
		VolatilityThreshold:  1.5,
		ATRWeight:            0.5,
		SpreadZWeight:        0.3,
		TickVolumeWeight:     0.2,
	}
}

// HighFrequencyConfig returns config optimized for high-frequency monitoring
func HighFrequencyConfig() SystemConfig {
	cfg := DefaultConfig()
	cfg.CandleInterval = 500 * time.Millisecond
	cfg.VolatilityWindowSize = 60
	cfg.VolatilityThreshold = 2.0
	cfg.TickBufferSize = 5000
	return cfg
}

// ConservativeConfig returns config for conservative volatility detection
func ConservativeConfig() SystemConfig {
	cfg := DefaultConfig()
	cfg.CandleInterval = 5 * time.Second
	cfg.VolatilityWindowSize = 20
	cfg.VolatilityThreshold = 2.5
	return cfg
}
