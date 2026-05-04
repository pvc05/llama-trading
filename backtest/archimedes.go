package backtest

import "math"

/* ts a bit of a misnomer, i am not actually calculating greeks cause those are for options
but these are just basic technical indicators but it sounds cool */

func ComputeMetrics(st PortfolioState) PerfMetrics {
	n := len(st.EquityCurve)
	if n < 2 {
		return PerfMetrics{} // no metrics, not enough data, early exit save compute
	}

	rets := make([]float64, 0, n-1) // returns per period
	for i := 1; i < n; i++ {
		r := (st.EquityCurve[i] - st.EquityCurve[i-1]) / st.EquityCurve[i-1] // simple return per period
		rets = append(rets, r)
	}

	totalRet := st.EquityCurve[n-1]/st.EquityCurve[0] - 1 // total return over period, this is basically a prefix sum so we can take the last one
	mu, sigma := meanStd(rets)                            // mean and stddev of returns per period

	annRet := math.Pow(1+mu, TRADINGPERIOD) - 1
	annVol := sigma * math.Sqrt(TRADINGPERIOD)

	sharpe := 0.0   // annualised risk adjusted return
	if annVol > 0 { // avoid div by 0
		sharpe = annRet / annVol
	}

	maxDD := maxDrawdown(st.EquityCurve)

	var wins, losses, sumWin, sumLoss float64
	// we want to get average PnL so we want to sum up wins and losses separately as +ve
	for _, tr := range st.Trades {
		if tr.PnL > 0 {
			wins++
			sumWin += tr.PnL
		} else if tr.PnL < 0 {
			losses++
			sumLoss += -tr.PnL
		}
	}

	totalTrades := wins + losses
	winRate := 0.0
	avgPNL := 0.0
	profitFactor := 0.0

	if totalTrades > 0 { // avoid div 0, shouldnt happen but just in case
		winRate = wins / totalTrades
		avgPNL = (sumWin - sumLoss) / totalTrades
	}
	if sumLoss > 0 {
		profitFactor = sumWin / sumLoss
	}

	return PerfMetrics{
		TotalReturn:      totalRet,
		AnnualizedReturn: annRet,
		AnnualizedVol:    annVol,
		Sharpe:           sharpe,
		MaxDrawdown:      maxDD,
		WinRate:          winRate,
		AvgTradePnL:      avgPNL,
		ProfitFactor:     profitFactor,
	}
}

func meanStd(xs []float64) (float64, float64) {
	// ts lowk just boilerplate calculations, nothing interesting here
	if len(xs) == 0 {
		return 0, 0
	}
	var sum float64
	for _, x := range xs {
		sum += x
	}
	mean := sum / float64(len(xs))
	var varSum float64
	for _, x := range xs {
		d := x - mean
		varSum += d * d
	}
	std := math.Sqrt(varSum / float64(len(xs)))
	return mean, std
}

func maxDrawdown(eq []float64) float64 {
	// max drawdown calculation is interesting, it measures the largest peak-to-trough decline
	// in the equity curve, expressed as a percentage of the peak value (i think)
	// useful for understanding risk
	if len(eq) == 0 {
		return 0
	}
	peak := eq[0]
	maxDD := 0.0
	for _, v := range eq {
		if v > peak {
			peak = v
		}
		dd := (v - peak) / peak
		if dd < maxDD {
			maxDD = dd
		}
	}
	return math.Abs(maxDD)
}
