package backtest

import (
	"LlamaTrader/alpaca_adapter"
	"context"
	"time"

	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
)

var config *Config
var barData map[string][]Bar // symbol -> bars

func Init(strategy Strategy, start time.Time, end time.Time, n int, k int, context context.Context, logChan chan<- string) *alpaca_adapter.Trader {
	alpaca_adapter.Init(context, logChan) // i could put this also in main.go but i do not want to reuse the trader
	// rather, we want a clean start and a "clean" object, this is also for the future
	// where i may have multiple backtests running in parallel
	backtester := alpaca_adapter.GetTrader()
	symbols := alpaca_adapter.GetSymbols()

	config = &Config{
		Strategy: strategy,
		Start:    start,
		End:      end,
		N:        n,
		K:        k,
	}

	barData = make(map[string][]Bar)

	for _, symbol := range symbols {
		bars, err := FetchBars(backtester, symbol, start, end, marketdata.OneMin)
		if err != nil {
			logChan <- "Error fetching bars for " + symbol + ": " + err.Error()
		}
		barData[symbol] = bars
	}
	logChan <- "Size of barData map: " + string(rune(len(barData)))
	logChan <- "Backtest initialized from " + start.String() + " to " + end.String() +
		" with N=" + string(rune(n)) + " and K=" + string(rune(k))
	return backtester
}

func FetchBars(
	t *alpaca_adapter.Trader,
	symbol string,
	start, end time.Time,
	tf marketdata.TimeFrame,
) ([]Bar, error) {

	params := marketdata.GetBarsRequest{
		TimeFrame: tf,
		Start:     start,
		End:       end,
	}

	alpBars, err := t.Market.GetBars(symbol, params)
	if err != nil {
		return nil, err
	}

	out := make([]Bar, 0, len(alpBars))
	for _, b := range alpBars {
		out = append(out, Bar{
			Time:   b.Timestamp,
			Open:   b.Open,
			High:   b.High,
			Low:    b.Low,
			Close:  b.Close,
			Volume: float64(b.Volume),
		})
	}
	return out, nil
}
