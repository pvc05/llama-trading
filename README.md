# LlamaTrader

LlamaTrader is an algorithmic trading platform built in Go. It connects to the Alpaca brokerage API to execute trades in real time and includes a full backtesting engine to evaluate and optimise strategies on historical data. The interface runs entirely in the terminal, built with a clean TUI using Bubbletea.

---

## Features

- **Live trading** against Alpaca paper or live accounts via real-time market data streams
- **Backtesting engine** with a train/holdout split to find optimal strategy parameters without lookahead bias
- **Three strategy modes**: Momentum, Mean Reversion, and Mixed (regime-adaptive)
- **Technical indicators**: SMA, RSI, Bollinger Bands, and Stochastic Oscillator computed on rolling price windows
- **Terminal UI**: interactive dashboard to launch and monitor live sessions or backtests
- **Performance metrics**: Sharpe ratio, annualised return, max drawdown, win rate, profit factor, and more

---

## Getting Started

### Prerequisites

- Go 1.24 or later
- An [Alpaca](https://alpaca.markets) account (paper trading works out of the box)

### Setup

1. Clone the repository:
   ```bash
   git clone https://github.com/pvc05/llama-trading.git
   cd llama-trading
   ```

2. Install dependencies:
   ```bash
   go mod download
   ```

3. Create a `.env` file in the project root with your Alpaca credentials:
   ```
   API_KEY=your_api_key
   API_SECRET=your_api_secret
   API_URL=https://paper-api.alpaca.markets
   ```

4. Edit `assets.txt` to list the ticker symbols you want to trade, one per line.

5. Run the platform:
   ```bash
   go run main.go
   ```

---

## Project Structure

```
LlamaTrader/
├── main.go                  Entry point. Starts the Bubbletea TUI.
├── assets.txt               List of ticker symbols to trade or backtest.
│
├── alpaca_adapter/          Alpaca API integration layer.
│   ├── init.go              Loads credentials, initialises trade/market/stream clients.
│   ├── trader.go            Order execution: buy, sell, close positions.
│   ├── conn.go              Manages the real-time market data stream connection.
│   ├── main_loop.go         Core live trading loop: receives price updates and triggers signals.
│   └── get_vars.go          Accessor functions for shared adapter state.
│
├── logic/                   Strategy logic and technical indicators.
│   ├── strategy.go          Signal generation: combines indicators into buy/sell/hold decisions.
│   ├── structs.go           Core data types: StockInfo, PriceHistory, BollingerBand, BarData.
│   ├── consts.go            Shared constants (e.g. overbought/oversold thresholds).
│   ├── prices.go            Rolling price history management.
│   ├── sma.go               Simple Moving Average calculation.
│   ├── rsi.go               Relative Strength Index calculation.
│   ├── bb.go                Bollinger Bands calculation.
│   └── stoch.go             Stochastic Oscillator calculation.
│
├── backtest/                Backtesting engine.
│   ├── init.go              Loads historical bar data and sets backtest configuration.
│   ├── main.go              Entry point for the backtest run.
│   ├── engine.go            Orchestrates the train/holdout split and parameter search.
│   ├── backtest.go          Per-symbol backtest loop: iterates bars and applies strategy.
│   ├── strategies.go        Strategy implementations (Momentum, Mean Reversion, Mixed).
│   ├── configs.go           Config and parameter types (StrategyConfig, PortfolioConfig).
│   ├── portfolio.go         Simulated portfolio: position sizing, slippage, equity curve.
│   ├── data.go              Historical data loading and bar parsing.
│   └── archimedes.go        Performance metric computation (Sharpe, drawdown, win rate, etc.).
│
├── cli/                     Terminal UI built with Bubbletea.
│   ├── base/                Root model: manages navigation between screens.
│   ├── live/                Live trading screen: initialises adapter and streams logs.
│   └── backtest/            Backtest screen: collects parameters and streams results.
│
├── utils/                   Shared utilities.
│   ├── io.go                File reading helpers.
│   ├── hashmap.go           Generic hashmap implementation.
│   └── structs.go           Shared utility types.
│
├── tests/                   Unit tests for indicator calculations.
│   ├── sma_test.go
│   ├── rsi_test.go
│   ├── bb_test.go
│   └── utils.go
│
└── assets/                  Cached historical price data per symbol (used by the backtester).
```

---

## Trading Strategy

The live trading strategy combines four indicators to generate signals:

- **SMA (20 and 50 period)**: golden cross and death cross for trend direction
- **RSI (14 period)**: overbought (>70) and oversold (<30) conditions
- **Bollinger Bands (20 period, 2 std dev)**: price position relative to upper/lower bands
- **Stochastic Oscillator (14 period)**: momentum and crossover signals

Signals are only generated once all indicators have enough historical data. The strategy scales signal strength based on volatility: in high-volatility conditions it requires stronger confluence before entering a trade.

---

## Backtesting

The backtesting engine runs a train/holdout split across the configured date range:

1. **Parameter search (train set)**: the engine tests multiple hyperparameter combinations across the train window and selects the configuration with the highest Sharpe ratio per symbol.
2. **Holdout evaluation**: the best parameters per symbol are then evaluated on the held-out portion of the data to validate out-of-sample performance.

Three strategy modes are available:

| Strategy | Description |
|---|---|
| Momentum | Goes long when fast SMA > slow SMA and RSI is rising; short when the opposite holds. |
| Mean Reversion | Buys when price is below the lower Bollinger Band and RSI is oversold; sells when the inverse is true. |
| Mixed | Adapts between Momentum and Mean Reversion based on current volatility (Bollinger Band width). |

Reported metrics include: total return, annualised return, annualised volatility, Sharpe ratio, max drawdown, win rate, average trade PnL, and profit factor.

---

## Dependencies

| Package | Purpose |
|---|---|
| `alpacahq/alpaca-trade-api-go/v3` | Alpaca brokerage API client |
| `charmbracelet/bubbletea` | Terminal UI framework |
| `joho/godotenv` | `.env` file loading |
| `shopspring/decimal` | Precise decimal arithmetic for trade volumes |

---

## Disclaimer

This project is for educational and research purposes. Nothing here constitutes financial advice. Paper trading mode is strongly recommended before using real funds.
