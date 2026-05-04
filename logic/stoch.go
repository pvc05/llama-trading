package logic

// TODO : rework and verify logic

// calculateStochastic calculates the Stochastic Oscillator (%K and %D) for a given period
func calculateStochastic(prices []float64, period int) (k, d float64) {
	if len(prices) < period {
		return 0, 0
	}

	// Find highest high and lowest low
	high := prices[len(prices)-period]
	low := prices[len(prices)-period]
	for i := len(prices) - period; i < len(prices); i++ {
		if prices[i] > high {
			high = prices[i]
		}
		if prices[i] < low {
			low = prices[i]
		}
	}

	// Calculate %K
	if high-low == 0 {
		return 0, 0
	}
	lastPrice := prices[len(prices)-1]
	k = ((lastPrice - low) / (high - low)) * 100

	// Calculate %D (3-period SMA of %K)
	kValues := make([]float64, 3)
	for i := 0; i < 3 && len(prices) >= period+i; i++ {
		high := prices[len(prices)-period-i]
		low := prices[len(prices)-period-i]
		for j := len(prices) - period - i; j < len(prices)-i; j++ {
			if prices[j] > high {
				high = prices[j]
			}
			if prices[j] < low {
				low = prices[j]
			}
		}
		if high-low != 0 {
			kValues[i] = ((prices[len(prices)-1-i] - low) / (high - low)) * 100
		}
	}
	d = CalculateSMA(kValues, 3)

	return k, d
}
