package alpaca_adapter

import (
	"LlamaTrader/cli"
	"LlamaTrader/utils"
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/alpacahq/alpaca-trade-api-go/common"
)

func MainLoop(ctx context.Context, logChan chan<- string) {
	log := func(format string, args ...any) {
		msg := fmt.Sprintf(format, args...)
		select {
		case logChan <- msg:
		case <-ctx.Done():
		}
	}
	// Create reconnection channel
	reconnectChan := make(chan struct{})

	// Connect to stream with reconnection handling
	err := trader.ConnectStream(ctx, reconnectChan)
	utils.ErrorCheck(err, "Failed to connect stream")

	// Batch subscribe to all Symbols at once
	err = trader.Stream.SubscribeToBars(trader.HandleBar, Symbols...)
	utils.ErrorCheck(err, "Failed to subscribe to bars")

	log(utils.FmtInfo("Number of asset streams connected", strconv.Itoa(len(Symbols))))

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		log(utils.FmtInfo("Shutdown", "Closing all positions"))
		trader.CloseAllPositions()
		log(utils.FmtInfo("Shutdown", "Saving market data before exit"))
		cli.SaveAllMarketData(Symbols, stockInfoMap)
		ctx.Done() // Cancel context
		os.Exit(0)
	}()

	// Handle stream termination and reconnection
	go func() {
		for {
			select {
			case err := <-trader.Stream.Terminated():
				if err != nil {
					log(utils.FmtWarning("Stream terminated with error: " + err.Error() + ", attempting to reconnect"))
					reconnectChan <- struct{}{} // Trigger reconnection
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// Main trading loop
	for {
		select {
		case <-ctx.Done():
			return
		case <-reconnectChan:
			if err := trader.ConnectStream(ctx, reconnectChan); err != nil {
				log(utils.FmtError("Failed to reconnect to stream: " + err.Error()))
				time.Sleep(5 * time.Second) // Wait before retry
				continue
			}
			// Resubscribe to all Symbols
			if err := trader.Stream.SubscribeToBars(trader.HandleBar, Symbols...); err != nil {
				log(utils.FmtError("Failed to subscribe to market data stream: " + err.Error()))
				time.Sleep(5 * time.Second) // Wait before retry
				continue
			}
		default:
			isOpen, err := trader.IsMarketOpen()
			utils.ErrorCheckCont(err, "Failed to check market status")

			if !isOpen {
				time.Sleep(1 * time.Minute)
				continue
			}
			time.Sleep(100 * time.Millisecond)

			untilNextClose, err := trader.UntilMarketClose()
			utils.ErrorCheckCont(err, "Failed to check market status")
			log(utils.FmtInfo("Market update", "Time until next market close in "+
				strconv.Itoa(int(untilNextClose.Hours()))+" hours "+
				strconv.Itoa(int(untilNextClose.Minutes()))+" minutes"))
			time.Sleep(untilNextClose)

			log(utils.FmtInfo("Market update", "Market is closing in 15 minutes, pausing trading"))
			// Close all open positions
		}
	}
}
