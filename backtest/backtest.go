package backtest

import (
	"fmt"
	"time"
)

func runBacktest(bars []Bar, pcfg PortfolioConfig, param StrategyConfig, strategy Strategy,
	log func(format string, args ...any)) PortfolioState {
	state := PortfolioState{
		EquityCurve: make([]float64, 0, len(bars)),
		Times:       make([]time.Time, 0, len(bars)),
		Trades:      make([]Trade, 0),
		cash:        pcfg.StartingEquity,
	}

	for _, bar := range bars {

		sig := param.OnBar(bar, strategy)

		switch sig {
		case SideLong:
			state.SetTargetPosition(1.0, bar, pcfg) // GO LONG
		case SideShort:
			state.SetTargetPosition(-1.0, bar, pcfg) // GO SHORT
		case SideFlat:
			state.SetTargetPosition(0.0, bar, pcfg) // do nothing lmao
		}

		log(fmt.Sprintf("%s | close=%.2f | sig=%v",
			bar.Time.Format(time.RFC3339),
			bar.Close,
			sig,
		))
	}
	return state
}
