package backtest

import "LlamaTrader/logic"

// OnBar is called for every new candle; it returns the trade Side for next bar.
func (s *StrategyConfig) OnBar(bar Bar, strategy Strategy) Side {
	s.closingPrices = append(s.closingPrices, bar.Close)

	gains, losses := computeGainsLosses(s.closingPrices)
	s.gains = gains
	s.losses = losses

	// Need enough history for indicators
	if len(s.closingPrices) < max(s.FastSMA, s.SlowSMA, s.RSIPeriod, s.BBPeriod) {
		return SideFlat
	}

	switch strategy {
	case Momentum:
		return s.momentumSide()
	case MeanReversion:
		return s.meanReversionSide()
	case Mixed:
		return s.mixedSide()
	default:
		return SideFlat
	}
}
func (s *StrategyConfig) momentumSide() Side {
	closes := s.closingPrices // create copies as due to async calls this may change and cause issues
	gains := s.gains
	losses := s.losses

	fast := logic.CalculateSMA(closes, s.FastSMA)
	slow := logic.CalculateSMA(closes, s.SlowSMA)
	rsi := logic.CalculateRSI(gains, losses, s.RSIPeriod)

	// Simple example:
	//  - Long when fast SMA > slow SMA and RSI above 55
	//  - Short when fast SMA < slow SMA and RSI below 45
	//  - Flat otherwise
	if fast > slow && rsi > 55 {
		return SideLong
	}
	if fast < slow && rsi < 45 {
		return SideShort
	}
	return SideFlat
}

func (s *StrategyConfig) meanReversionSide() Side {
	closes := s.closingPrices // create copies as due to async calls this may change and cause issues
	gains := s.gains
	losses := s.losses

	bb := logic.CalculateBollingerBands(closes, s.BBPeriod, s.BBStdDev)
	upper := bb.Upper
	lower := bb.Lower

	rsi := logic.CalculateRSI(gains, losses, s.RSIPeriod)
	last := closes[len(closes)-1]

	//  - Long if price below lower band and RSI < 30 (oversold)
	//  - Short if price above upper band and RSI > 70 (overbought)
	if last < lower && rsi < 30 {
		return SideLong
	}
	if last > upper && rsi > 70 {
		return SideShort
	}
	return SideFlat
}

func (s *StrategyConfig) mixedSide() Side {
	// Example “regime switch”:
	//  - If volatility (band width) is high -> use momentum
	//  - If volatility is low / price hugging bands -> use mean reversion
	closes := s.closingPrices
	bb := logic.CalculateBollingerBands(closes, s.BBPeriod, s.BBStdDev)
	upper := bb.Upper
	lower := bb.Lower
	mid := bb.Middle

	// Band width as a fraction of mid band
	bandWidth := (upper - lower) / mid

	if bandWidth > 0.05 { // high volatility regime: momentum
		return s.momentumSide()
	}
	// low-vol chop: mean reversion
	return s.meanReversionSide()
}

func computeGainsLosses(closes []float64) (gains, losses []float64) {
	gains = make([]float64, 0, len(closes)-1)
	losses = make([]float64, 0, len(closes)-1)

	for i := 1; i < len(closes); i++ {
		diff := closes[i] - closes[i-1]
		if diff > 0 {
			gains = append(gains, diff)
			losses = append(losses, 0)
		} else {
			gains = append(gains, 0)
			losses = append(losses, -diff)
		}
	}
	return
}
