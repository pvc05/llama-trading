package logic

// CalculateRSI calculates the Relative Strength Index
func CalculateRSI(gains, losses []float64, period int) float64 {
	if len(gains) < period || len(losses) < period {
		return 0
	}

	var avgGain, avgLoss float64
	// Calculate initial averages
	for i := len(gains) - period; i < len(gains); i++ {
		avgGain += gains[i]
		avgLoss += losses[i]
	}

	avgGain = avgGain / float64(period)
	avgLoss = avgLoss / float64(period)

	if avgLoss == 0 {
		return 100
	}

	rs := avgGain / avgLoss
	return 100 - (100 / (1 + rs))
}
