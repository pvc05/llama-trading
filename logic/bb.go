package logic

import "math"

func CalculateBollingerBands(prices []float64, period int, stdDev float64) BollingerBand {
	if len(prices) < period {
		return BollingerBand{}
	}

	sma := CalculateSMA(prices, period)
	variance := 0.0

	for i := len(prices) - period; i < len(prices); i++ {
		diff := prices[i] - sma
		variance += diff * diff
	}

	sd := math.Sqrt(variance / float64(period))

	return BollingerBand{
		Upper:  sma + (sd * stdDev),
		Middle: sma,
		Lower:  sma - (sd * stdDev),
	}
}
