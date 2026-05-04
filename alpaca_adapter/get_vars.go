package alpaca_adapter

import (
	"LlamaTrader/logic"
	"LlamaTrader/utils"

	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
)

func GetTrader() *Trader {
	return trader
}

func GetStockInfoMap() *utils.HashMap {
	return stockInfoMap
}

func GetAllStockList() []logic.StockInfo {
	return allStockList
}

func GetAccountInfo() *alpaca.Account {
	return accountInfo
}

func GetSymbols() []string {
	return Symbols
}
