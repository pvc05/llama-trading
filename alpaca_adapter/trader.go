package alpaca_adapter

import (
	"LlamaTrader/logic"
	"LlamaTrader/utils"
	"fmt"
	"time"

	"github.com/shopspring/decimal"

	_ "github.com/alpacahq/alpaca-trade-api-go/common"
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata/stream"
)

type Trader struct {
	Client *alpaca.Client
	Market *marketdata.Client
	Stream *stream.StocksClient
}

func (t *Trader) HandleBar(bar stream.Bar) {
	// Get stock info from map
	stock, exists := stockInfoMap.Get(bar.Symbol)
	if !exists {
		panic("Stock not found in stock info map: " + bar.Symbol)
	}

	// Preload historical data if needed, will work once I open live account
	/*
		if len(stock.History.Prices) < 40 {
			end := bar.Timestamp.Add(time.Minute)
			start := end.Add(-50 * time.Minute)

			bars, err := t.market.GetBars(
				bar.Symbol,
				marketdata.GetBarsRequest{
					TimeFrame:  marketdata.OneMin,
					Start:      start,
					End:        end,
				},
			)
			if err != nil {
				errorCheckCont(err, "Failed to get historical data for "+bar.Symbol)
			} else {
				for _, bar := range bars {
					updatePriceHistory(&stock.History, bar.Close)
				}
				printInfo("Preloaded data for "+bar.Symbol,
					fmt.Sprintf("Loaded %d historical bars", len(bars)))
			}
		}
	*/

	// Update current Price and volume
	stock.Price = bar.Close
	stock.Volume = float64(bar.Volume)

	utils.FmtInfo("Reached handleBar for stock:", bar.Symbol)
	utils.FmtInfo("Current Price", fmt.Sprintf("%.2f", stock.Price))

	// Run technical analysis
	logic.AnalyzeStock(stock)

	// Check for trading signals
	b := logic.ShouldTrade(stock)
	if b {
		t.ExecuteTrades(stock)
	}
}

func (t *Trader) ExecuteTrades(stock *logic.StockInfo) {
	// Check existing orders first
	orders, err := t.Client.GetOrders(alpaca.GetOrdersRequest{
		Status:  "open",
		Symbols: []string{stock.Symbol},
	})

	if err != nil {
		utils.FmtError(fmt.Sprintf("Failed to list orders for %s: %v", stock.Symbol, err))
		return
	}

	// If there's an existing order, validate aGainst new signal
	if len(orders) > 0 {
		existingOrder := orders[0]

		// If trying to sell while having a buy order or vice versa, skip
		if (existingOrder.Side == "buy" && stock.Signal == "sell") ||
			(existingOrder.Side == "sell" && stock.Signal == "buy") {
			utils.FmtInfo("Skipping trade",
				fmt.Sprintf("Existing %s order conflicts with new %s signal for %s",
					existingOrder.Side, stock.Signal, stock.Symbol))
			return
		}

		// If same direction, check if Price update needed
		if existingOrder.Side == stock.Signal {
			newPrice := alpaca.RoundLimitPrice(decimal.NewFromFloat(stock.Price), stock.Signal)
			if !(existingOrder.LimitPrice == newPrice) {
				utils.FmtInfo("Updating order Price",
					fmt.Sprintf("Symbol: %s, Old: %s, New: %s",
						stock.Symbol, existingOrder.LimitPrice, newPrice))
				return
			}
			// If same Price, no action needed
			return
		}
	}

	// Place new order if no conflicts
	volume := logic.DetermineTradeVolume(stock)
	utils.FmtInfo("Executing trade for stock:", stock.Symbol)
	utils.FmtInfo("Trading stock", string(stock.Signal))

	_, err = t.Client.PlaceOrder(alpaca.PlaceOrderRequest{
		Symbol:        stock.Symbol,
		Qty:           &volume,
		Side:          stock.Signal,
		Type:          "limit",
		LimitPrice:    alpaca.RoundLimitPrice(decimal.NewFromFloat(stock.Price), stock.Signal),
		TimeInForce:   "day",
		ExtendedHours: true,
	})

	if err != nil {
		utils.ErrorCheckCont(err, "Failed to place order for stock: "+stock.Symbol)
	} else {
		utils.FmtInfo("Placed order for stock:"+stock.Symbol,
			fmt.Sprintf("Signal: %s Volume: %s", string(stock.Signal), volume.String()))
	}
}

func (t *Trader) CloseAllPositions() {
	// Get all open positions
	positions, err := t.Client.GetPositions()
	if err != nil {
		utils.FmtError(fmt.Sprintf("Failed to get positions: %v", err))
		return
	}

	// Close each position
	for _, position := range positions {
		_, err := t.Client.ClosePosition(position.Symbol, alpaca.ClosePositionRequest{})
		if err != nil {
			utils.FmtError(fmt.Sprintf("Failed to close position for %s: %v", position.Symbol, err))
			continue
		}
		utils.FmtInfo("Closed position", fmt.Sprintf("Symbol: %s, Quantity: %s", position.Symbol, position.Qty))
	}

	// Cancel all open orders
	err = t.Client.CancelAllOrders()
	if err != nil {
		utils.FmtError(fmt.Sprintf("Failed to cancel open orders: %v", err))
		return
	}
	utils.FmtInfo("Position cleanup", "All positions closed and orders canceled")
}

func (t *Trader) IsMarketOpen() (bool, error) {
	clock, err := t.Client.GetClock()
	utils.ErrorCheck(err, "Failed to get market clock")
	if clock.IsOpen {
		return true, nil
	}
	timeToOpen := int(clock.NextOpen.Sub(clock.Timestamp).Minutes())
	fmt.Printf("%d minutes until next market open\n", timeToOpen)
	return false, nil
}

func (t *Trader) UntilMarketClose() (time.Duration, error) {
	clock, err := t.Client.GetClock()
	utils.ErrorCheck(err, "Failed to get market clock")
	untilClose := clock.NextClose.Sub(clock.Timestamp)
	return untilClose - 15*time.Minute, nil
}

func (t *Trader) preloadHistoricalData(symbol string, stock *logic.StockInfo) error {
	bars, err := utils.LoadMarketData(symbol)
	if err != nil {
		utils.FmtWarning(fmt.Sprintf("Could not load historical data for %s: %v", symbol, err))
		return err
	}

	// Initialize history with loaded data
	for _, bar := range bars {
		logic.UpdatePriceHistory(&stock.History, bar.Close, true)

		if len(stock.History.Prices) >= 50 {
			stock.SMA20 = logic.CalculateSMA(stock.History.Prices, 20)
			stock.SMA50 = logic.CalculateSMA(stock.History.Prices, 50)
			stock.RSI = logic.CalculateRSI(stock.History.Gains, stock.History.Losses, 14)
			stock.Price = bar.Close
			stock.Volume = float64(bar.Volume)
		}
	}

	utils.FmtInfo("Loaded historical data for "+symbol,
		fmt.Sprintf("Loaded %d bars, Current Price: %.2f", len(bars), stock.Price))
	return nil
}
