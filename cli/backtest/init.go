package cli

import (
	"LlamaTrader/backtest"
	"context"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

type BacktestModel struct {
	output   string
	Strategy backtest.Strategy
	input    string
	finished bool
	logs     []string
	N        int
	K        int
	Start    time.Time
	End      time.Time
	ch       chan string
	ctx      context.Context
	cancel   context.CancelFunc
}

type backtestResult struct {
	result string
	err    error
}

func NewBacktestModel() BacktestModel {
	return BacktestModel{
		output:   "",
		input:    "",
		logs:     []string{"Starting backtest..."},
		finished: false,
		N:        0,
		K:        0,
	}
}

func (m BacktestModel) Init() (BacktestModel, tea.Cmd) {
	ctx, cancel := context.WithCancel(context.Background())
	ch := make(chan string, 1000) // limit buffer size to avoid big memory

	m.ctx = ctx
	m.cancel = cancel
	m.ch = ch

	backtest.Init(m.Strategy, m.Start, m.End, m.N, m.K, ctx, ch)

	// start live trading in background, same logic as live so i omit comment
	go func() {
		defer close(ch)
		backtest.RunBacktestEngine(ctx, ch)
	}()

	return m, waitForBacktest(ch)
}

func (m BacktestModel) Done() bool {
	return m.finished
}

func waitForBacktest(ch <-chan string) tea.Cmd {
	return func() tea.Msg {
		line, ok := <-ch // read from channel
		if !ok {
			// channel closed, live session over, use special chr
			return backtestResult{result: "§", err: nil}
		}
		return backtestResult{result: line, err: nil}
	}
}
