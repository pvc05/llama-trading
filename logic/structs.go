package logic

import (
	"time"

	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
)

type BarData struct {
	Timestamp time.Time
	Open      float64
	High      float64
	Low       float64
	Close     float64
	Volume    int64
}

type BollingerBand struct {
	Upper  float64
	Middle float64
	Lower  float64
}

// PriceHistory maintains a rolling window of prices for calculations for SMA, RSI, etc.
type PriceHistory struct {
	Prices []float64
	Gains  []float64
	Losses []float64
}

type StockInfo struct {
	Symbol  string       // Stock name
	Price   float64      // Current price of the stock
	SMA20   float64      // 20-day Simple Moving Average
	SMA50   float64      // 50-day Simple Moving Average
	RSI     float64      // Relative Strength Index
	StdDev  float64      // Standard Deviation for Bollinger Bands
	Volume  float64      // Trading volume
	History PriceHistory // Price history for technical indicators
	Signal  alpaca.Side  // Buy or sell signal
}
