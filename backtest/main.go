package backtest

import (
	"LlamaTrader/utils"
	"context"
	"fmt"
)

func setParams() Params {
	return Params{
		{FastSMA: 10, SlowSMA: 30, RSIPeriod: 14, BBPeriod: 20, BBStdDev: 2.0},
		{FastSMA: 20, SlowSMA: 50, RSIPeriod: 14, BBPeriod: 20, BBStdDev: 2.0},
		{FastSMA: 5, SlowSMA: 15, RSIPeriod: 14, BBPeriod: 20, BBStdDev: 2.0},
	}
}

// RunBacktestEngine Start the engine, this is akin to a hyper-param test train split
func RunBacktestEngine(context context.Context, logChan chan<- string) {
	log := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		select {
		case logChan <- msg:
		case <-context.Done():
		}
	}
	pcfg := PortfolioConfig{
		StartingEquity: 100000.0,
		Slippage:       0.01,
	}
	params := setParams()

	initBestMetrics := PerfMetrics{
		TotalReturn:      -1e9,
		AnnualizedReturn: -1e9,
		AnnualizedVol:    1e9,
		Sharpe:           -1e9,
		MaxDrawdown:      1e9,
		WinRate:          -1e9,
		AvgTradePnL:      -1e9,
		ProfitFactor:     -1e9,
	}

	bestMetricsPerSymbol := make(map[string]PerfMetrics) // keep a map of best metrics per symbol since metric can vary per symbol
	bestParamsPerSymbol := make(map[string]StrategyConfig)

	// have some initial metrics to compare against
	for symbol := range barData {
		bestMetricsPerSymbol[symbol] = initBestMetrics
	}
	log(utils.FmtTitle("Starting train-set param search backtests"))
	log(utils.FmtBars())
	for symbol := range barData {
		for _, param := range params {
			log("Starting backtest for symbol: %s", symbol)
			retState := runBacktest(barData[symbol], pcfg, param, config.Strategy, log)

			// Calculate metrics
			metrics := ComputeMetrics(retState)

			log("Backtest completed for symbol: " + symbol)
			log("Performance Metrics: " + metrics.String())

			bestSharpe := bestMetricsPerSymbol[symbol].Sharpe

			if metrics.Sharpe > bestSharpe { // we care about sharpe the most, other metrics are secondary
				/* i think this holds for most cases since sharpe measure return per risk and all we want to do is minimise risk while increasing return
				also in line with what i've heard from funds
				keep for now, might change later */
				log("New best metrics found with Sharpe: %.2f (previous best: %.2f)", metrics.Sharpe, bestSharpe)
				bestMetricsPerSymbol[symbol] = metrics
				bestParamsPerSymbol[symbol] = param // store the best param no matter what
			}
		}
	}

	/* now we can test on the best params on a holdout set
	ts should work since no data leakage happens in time series data
	as we take N-K: for "training" and hold out the rest. ts chronologically ordered so there shouldn't be leakage in any cases */

	log(utils.FmtTitle("Starting holdout backtests with best params"))
	log(utils.FmtBars())
	for symbol := range barData {
		bestMetric, exists := bestMetricsPerSymbol[symbol]
		if !exists {
			log("No best metrics found for symbol: %s, skipping holdout test", symbol)
			continue
		}
		log("Starting holdout backtest for symbol: %s with best metrics Sharpe: %.2f", symbol, bestMetric.Sharpe)

		param := bestParamsPerSymbol[symbol]

		// run holdout backtest
		retState := runBacktest(barData[symbol], pcfg, param, config.Strategy, log)

		metrics := ComputeMetrics(retState)

		log(utils.FmtInfo("Success", "Backtest completed for symbol: "+symbol))
		log(utils.FmtInfo("Metrics", "Performance Metrics: ") + metrics.String())
	}
}
