package cli

import (
	cliB "LlamaTrader/cli/backtest"
	cliL "LlamaTrader/cli/live"

	tea "github.com/charmbracelet/bubbletea"
)

const (
	screenMain int = iota // apparently this is a like an enum iterator/incrementor?
	screenLive
	screenBacktest
)

type BaseModel struct {
	Screen int
	Input  string   // command line text
	Logs   []string // append logs from actions

	Live     cliL.LiveModel
	Backtest cliB.BacktestModel

	isRunningBacktest bool
}

func NewModel() BaseModel {
	return BaseModel{
		Screen:            screenMain,
		Input:             "",
		Logs:              []string{},
		isRunningBacktest: false,
	}
}

func (m BaseModel) Init() tea.Cmd {
	return nil // no async work yet
}
