package logic

import "math"

// UpdatePriceHistory adds a new price and maintains the history window
func UpdatePriceHistory(history *PriceHistory, price float64, preload bool) {
	// Add new price
	history.Prices = append(history.Prices, price)

	// Calculate gain/loss if we have at least 2 Prices
	if len(history.Prices) >= 2 {
		change := price - history.Prices[len(history.Prices)-2]
		if change > 0 {
			history.Gains = append(history.Gains, change)
			history.Losses = append(history.Losses, 0)
		} else {
			history.Gains = append(history.Gains, 0)
			history.Losses = append(history.Losses, math.Abs(change)) // Use absolute value
		}
	} else {
		// Initialize first gain/loss as 0
		history.Gains = append(history.Gains, 0)
		history.Losses = append(history.Losses, 0)
	}

	// Keep only the most recent 50 Prices
	if len(history.Prices) > 50 {
		history.Prices = history.Prices[1:]
	}

	// Keep Gains/Losses in sync with Prices
	if len(history.Gains) > 49 { // 50-1 because Gains/Losses are calculated from differences
		history.Gains = history.Gains[1:]
		history.Losses = history.Losses[1:]
	}
}
