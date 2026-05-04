package backtest

import (
	"fmt"
	"time"
)

var TRADINGPERIOD float64 = 98280 // total trading periods in a year
// and assuming 6.5 (390 mins) hours in a trading day for 252 days (standard uptime for alpaca API)

type Bar struct { // std bar def lowk just for getting alpaca data into one structure
	Time   time.Time
	Open   float64
	High   float64
	Low    float64
	Close  float64
	Volume float64
}

type PortfolioState struct {
	EquityCurve []float64
	Times       []time.Time
	Trades      []Trade

	cash     float64
	position float64 // shares (+ long, - short)
	avgPrice float64
}

type Trade struct {
	EntryTime time.Time
	ExitTime  time.Time
	EntryPx   float64
	ExitPx    float64
	Side      Side
	Qty       float64
	PnL       float64
}

type PerfMetrics struct {
	TotalReturn      float64 // total return over the period
	AnnualizedReturn float64 // annualized return (projected ie if i was to keep this strategy for a year)
	AnnualizedVol    float64 // annualized volatility
	Sharpe           float64 // risk adjusted return
	MaxDrawdown      float64 // maximum drawdown observed (see comment in calc func)
	WinRate          float64 // percentage of winning trades
	AvgTradePnL      float64 // average PnL per trade
	ProfitFactor     float64 // sum of wins / sum of losses of total portfolio
}

func (pm *PerfMetrics) String() string {
	return fmt.Sprintf(
		"Total Return: %.2f%%\nAnnualized Return: %.2f%%\nAnnualized Volatility: %.2f%%\nSharpe Ratio: %.2f\nMax Drawdown: %.2f%%\nWin Rate: %.2f%%\nAverage Trade PnL: %.2f\nProfit Factor: %.2f\n",
		pm.TotalReturn*100,
		pm.AnnualizedReturn*100,
		pm.AnnualizedVol*100,
		pm.Sharpe,
		pm.MaxDrawdown*100,
		pm.WinRate*100,
		pm.AvgTradePnL,
		pm.ProfitFactor,
	)
}
