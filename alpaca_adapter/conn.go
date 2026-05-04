package alpaca_adapter

import (
	"LlamaTrader/utils"
	"context"
)

// ConnectStream Helper function for stream connection
func (t *Trader) ConnectStream(ctx context.Context, reconnectChan chan struct{}) error {
	if err := t.Stream.Connect(ctx); err != nil {
		utils.FmtError("Failed to connect to stream: " + err.Error())
		return err
	}
	return nil
}
