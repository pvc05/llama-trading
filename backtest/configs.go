package backtest

import "time"

type Config struct {
	Strategy Strategy
	Start    time.Time
	End      time.Time
	N        int
	K        int
}

type PortfolioConfig struct {
	StartingEquity float64
	Slippage       float64 // slippage per trade (idk what unit this is tbh)
	// thanks to the dude at RCM for helping me realize I need to consider this asw
}

type StrategyConfig struct {
	closingPrices []float64
	gains         []float64
	losses        []float64

	// hyperparameters
	FastSMA   int
	SlowSMA   int
	RSIPeriod int
	BBPeriod  int
	BBStdDev  float64
}

type Params []StrategyConfig
