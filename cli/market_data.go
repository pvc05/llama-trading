package cli

import (
	"LlamaTrader/logic"
	"LlamaTrader/utils"
	"fmt"
	"time"
)

// SaveAllMarketData Save all market data for the given symbols
func SaveAllMarketData(symbols []string, stockInfoMap *utils.HashMap) {
	utils.FmtInfo("Saving market data", "Started")
	for _, Symbol := range symbols {
		stock, exists := stockInfoMap.Get(Symbol)
		if !exists {
			continue
		}

		// Convert price history to BarData
		bars := make([]logic.BarData, len(stock.History.Prices))
		now := time.Now()
		for i := range stock.History.Prices {
			bars[i] = logic.BarData{
				Timestamp: now.Add(-time.Duration(len(stock.History.Prices)-i) * time.Minute),
				Close:     stock.History.Prices[i],
				Volume:    int64(stock.Volume),
				// Set other fields to close price as fallback
				Open: stock.History.Prices[i],
				High: stock.History.Prices[i],
				Low:  stock.History.Prices[i],
			}
		}

		if err := utils.SaveMarketData(Symbol, bars); err != nil {
			utils.FmtError(fmt.Sprintf("Failed to save data for %s: %v", Symbol, err))
		}
	}
	utils.FmtInfo("Saving market data", "Completed")
}
