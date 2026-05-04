package logic

import (
	"math"

	"github.com/shopspring/decimal"
)

// ShouldTrade determines if we should execute trades based on technical indicators
func ShouldTrade(stock *StockInfo) bool {
	// DONT trade until we have enough data for all indicators
	if stock.SMA20 == 0 || stock.SMA50 == 0 || stock.RSI == 0 {
		return false
	}

	isOverbought := stock.RSI > 70
	isOversold := stock.RSI < 30

	goldCross := stock.SMA20 > stock.SMA50  // Bullish signal
	deathCross := stock.SMA20 < stock.SMA50 // Bearish signal

	isVolatile := stock.StdDev/stock.Price > 0.02 // 2% threshold

	bb := CalculateBollingerBands(stock.History.Prices, 20, 2.0)

	// Calculate Stochastic
	stochK, stochD := calculateStochastic(stock.History.Prices, 14)

	// Strong signals in volatile conditions
	if isVolatile {
		if stock.Price <= bb.Lower && stochK < stochOversold && stochK > stochD {
			// Strong buy: Price at Lower band + stoch oversold + stoch crossing up
			stock.Signal = "buy"
			return true
		}
		if stock.Price >= bb.Upper && stochK > stochOverbought && stochK < stochD {
			// Strong sell: Price at Upper band + stoch overbought + stoch crossing down
			stock.Signal = "sell"
			return true
		}
	}

	// Momentum signals
	if stock.Price <= bb.Lower && isOversold && stochK < stochOversold {
		// Buy signal: Price at Lower band + RSI oversold + stoch oversold
		stock.Signal = "buy"
		return true
	}
	if stock.Price >= bb.Upper && isOverbought && stochK > stochOverbought {
		// Sell signal: Price at Upper band + RSI overbought + stoch overbought
		stock.Signal = "sell"
		return true
	}

	// Trend following signals
	if stock.Price > bb.Middle && stochK > stochD && goldCross {
		// Buy signal: Price above middle band + stoch momentum up + golden cross
		stock.Signal = "buy"
		return true
	}
	if stock.Price < bb.Middle && stochK < stochD && deathCross {
		// Sell signal: Price below middle band + stoch momentum down + death cross
		stock.Signal = "sell"
		return true
	}

	return false
}

func DetermineTradeVolume(stock *StockInfo) decimal.Decimal {
	// This function will determine the volume of stocks to trade based on the signal.
	// For now, we will return a fixed volume for simplicity.
	// In a real implementation, this could be based on account balance, risk management, etc.
	return decimal.NewFromInt(1)
}

func AnalyzeStock(stock *StockInfo) {
	history := &stock.History

	// Update price history
	UpdatePriceHistory(history, stock.Price, false)

	if len(history.Prices) < 50 {
		return
	}

	// Only calculate indicators if we have enough data
	if len(history.Prices) >= 20 {
		stock.SMA20 = CalculateSMA(history.Prices, 20)

		// Calculate Standard Deviation using SMA20
		mean := stock.SMA20
		sumSquares := 0.0
		for i := len(history.Prices) - 20; i < len(history.Prices); i++ {
			diff := history.Prices[i] - mean
			sumSquares += diff * diff
		}
		stock.StdDev = math.Sqrt(sumSquares / 20)
	}

	if len(history.Prices) >= 50 {
		stock.SMA50 = CalculateSMA(history.Prices, 50)
	}

	if len(history.Gains) >= 14 && len(history.Losses) >= 14 {
		stock.RSI = CalculateRSI(history.Gains, history.Losses, 14)
	}
}
