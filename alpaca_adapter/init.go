package alpaca_adapter

import (
	"LlamaTrader/logic"
	"LlamaTrader/utils"
	"context"
	"fmt"
	"os"

	_ "github.com/alpacahq/alpaca-trade-api-go/common"
	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata/stream"
	"github.com/joho/godotenv"
)

var trader *Trader
var stockInfoMap *utils.HashMap
var allStockList []logic.StockInfo
var accountInfo *alpaca.Account
var Symbols []string

const feed = "iex" // Use IEX feed for real-time data

func Init(ctx context.Context, logChan chan<- string) {
	// Load environment variables from .env file
	err := godotenv.Load()
	utils.ErrorCheck(err, "Failed to load .env file")

	apiKey := os.Getenv("API_KEY")
	apiSecret := os.Getenv("API_SECRET")
	baseURL := os.Getenv("API_URL")

	trader = &Trader{}

	trader.Client = alpaca.NewClient(alpaca.ClientOpts{
		APIKey:    apiKey,
		APISecret: apiSecret,
		BaseURL:   baseURL,
	})

	trader.Market = marketdata.NewClient(marketdata.ClientOpts{
		APIKey:    apiKey,
		APISecret: apiSecret,
		BaseURL:   baseURL,
	})

	trader.Stream = stream.NewStocksClient(feed,
		stream.WithCredentials(apiKey, apiSecret),
		stream.WithLogger(stream.ErrorOnlyLogger()), // disable all logs here for CLI
	)

	log := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		select {
		case logChan <- msg:
		case <-ctx.Done():
		}
	}

	// Close all positions at startup
	log(utils.FmtInfo("Startup", "Closing all positions from previous session"))
	trader.CloseAllPositions()

	stockList, err := utils.ReadFile("assets.txt")
	utils.ErrorCheck(err, "Failed to read assets file")

	stockInfoMap = utils.NewHashMap(len(stockList))

	for _, stock := range stockList {
		si := logic.StockInfo{
			Symbol: stock,
			Price:  0,
			SMA20:  0,
			SMA50:  0,
			RSI:    0,
			StdDev: 0,
			Volume: 0,
			History: logic.PriceHistory{ // put most recent 50 prices for signals
				Prices: make([]float64, 0, 50),
				Gains:  make([]float64, 0, 50),
				Losses: make([]float64, 0, 50),
			},
		}
		allStockList = append(allStockList, si)
		stockInfoMap.Put(stock, &si) // Add stock to hashmap
	}

	// Extract Symbols from allStockList
	Symbols = stockInfoMap.GetKeys()

	account, err := trader.Client.GetAccount()
	accountInfo = account
	utils.ErrorCheck(err, "")
	log(utils.FmtInfo("Account ID", accountInfo.ID))
	log(utils.FmtInfo("Account status", accountInfo.Status))
	log(utils.FmtInfo("Account cash", accountInfo.Cash.String()))
	log(utils.FmtBars())
}
