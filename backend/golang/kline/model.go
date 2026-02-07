package kline

import "time"

type CandleRequest struct {
	Instrument string
	Interval   string
	Start      time.Time
	End        time.Time
}

// CandleResponse represents a single candlestick
type CandleResponse struct {
	Timestamp int64   // Unix timestamp in milliseconds (UTC)
	Open      float64 // Open price
	High      float64 // Highest price
	Low       float64 // Lowest price
	Close     float64 // Close price
	Volume    float64 // Trading volume (base currency or contracts)
	VolumeCcy float64 // Volume in quote currency (e.g., BTC/USDT: USDT)
	Confirmed bool    // Whether the candle is completed
}

func ConstructCandle(
	timestamp int64,
	open, high, low, closeVal float64,
	volume, volumeCcy, volumeQuote float64,
	confirmed bool,
) CandleResponse {
	return CandleResponse{
		Timestamp: timestamp,
		Open:      open,
		High:      high,
		Low:       low,
		Close:     closeVal,
		Volume:    volume,
		VolumeCcy: volumeCcy,
		Confirmed: confirmed,
	}
}
