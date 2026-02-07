package kline

// KlineParser defines the interface for parsing candlesticks from exchanges
type KlineParser interface {
	// ParseCandles fetches candles for a given instrument, interval, and time range
	ParseCandles(CandleRequest) ([]CandleResponse, error)
	// SetConcurrency sets the number of concurrent requests
	SetConcurrency(n int)
	// SupportedIntervals returns exchange-specific intervals
	SupportedIntervals() []string
}
