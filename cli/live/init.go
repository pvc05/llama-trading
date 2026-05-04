package cli

import (
	"LlamaTrader/alpaca_adapter"
	"context"

	tea "github.com/charmbracelet/bubbletea"
)

type LiveModel struct {
	logs     []string
	ch       chan string
	ctx      context.Context
	cancel   context.CancelFunc
	finished bool
	err      error
}

type liveResult struct {
	result string
	err    error
}

func NewLiveModel() LiveModel {
	return LiveModel{
		logs: []string{"Starting live trading..."},
	}
}

func (m LiveModel) Done() bool { return m.finished }

// Init sets up context, channel and starts the live loop
func (m LiveModel) Init() (LiveModel, tea.Cmd) {
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan string, 100) // limit buffer size to avoid big memory

	m.ctx = ctx
	m.cancel = cancel
	m.ch = ch

	alpaca_adapter.Init(ctx, ch)

	// start live trading in background
	go func() {
		defer close(ch)
		alpaca_adapter.MainLoop(ctx, ch)
		// we can't send tea.Msg directly from here, so we just
		// record the error on the model via tradeDoneMsg when
		// waitForTradeLogCmd sees the channel close.
	}()

	return m, waitForTradeLogCmd(ch)
}

// waits for a single log line (or close) and returns a Msg
func waitForTradeLogCmd(ch <-chan string) tea.Cmd {
	return func() tea.Msg {
		line, ok := <-ch
		if !ok {
			// channel closed, live session over, use special chr
			return liveResult{result: "§", err: nil}
		}
		return liveResult{result: line, err: nil}
	}
}
