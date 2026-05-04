package cli

import (
	"LlamaTrader/backtest"
	cliB "LlamaTrader/cli/backtest"
	cliL "LlamaTrader/cli/live"
	"LlamaTrader/utils"
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func (m BaseModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.Screen {
	case screenMain:
		return m.updateMainMenu(msg)
	case screenLive:
		var cmd tea.Cmd
		m.Live, cmd = m.Live.Update(msg)
		if m.Live.Done() {
			m.Logs = append(m.Logs, "Live session finished.")
			m.Screen = screenMain
		}
		return m, cmd
	case screenBacktest:
		var cmd tea.Cmd
		m.Backtest, cmd = m.Backtest.Update(msg)
		if m.Backtest.Done() {
			m.Logs = append(m.Logs, utils.FmtInfo("Success", "Trading job finished."))
			m.Screen = screenMain
		}
		return m, cmd
	default:
		return m, nil
	}
}

func (m BaseModel) updateMainMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.Type {

		case tea.KeyBackspace, tea.KeyDelete: // delete last chr for n times pressed
			if len(m.Input) > 0 {
				m.Input = m.Input[:len(m.Input)-1]
			}

		case tea.KeyEnter: // execute
			cmdStr := m.Input
			m.Input = ""

			if m.isRunningBacktest {
				// get second input after requesting backtest
				m.isRunningBacktest = false
				return m.handleBacktestStrategy(cmdStr)
			}

			return m.handleCommand(cmdStr) // other normal commands

		case tea.KeyRunes: // printable chrs
			m.Input += string(msg.Runes)

		case tea.KeySpace:
			m.Input += " "

		default:
			// lowk do nothing and ignore
		}
	}

	return m, nil
}

func (m BaseModel) handleCommand(cmdStr string) (tea.Model, tea.Cmd) {
	switch cmdStr {
	case "trade":
		// start live trading screen
		m.Live = cliL.NewLiveModel()
		var cmd tea.Cmd
		m.Live, cmd = m.Live.Init()
		m.Screen = screenLive
		return m, cmd

	case "backtest":
		// ask for strategy, defer start to handleBacktestStrategy
		m.isRunningBacktest = true
		m.Logs = append(m.Logs, "Enter options in format strategy timePast n k: \nStrategy: momentum (p) | mixed (x) | mean-reversion (r):\ntimePast: gets number of bars from today in no of days, e.g., 30 = last 30 days of bars\nn: last n bars for \"training\"\nk: cross validation on n-k bars\nExample input: momentum 30 100 20")
		return m, nil

	case "quit", "exit":
		return m, tea.Quit

	case "":
		// do nothing lowk
		return m, nil

	default:
		m.Logs = append(m.Logs, fmt.Sprintf("Unknown command: %q", cmdStr))
		return m, nil
	}
}

func (m BaseModel) handleBacktestStrategy(input string) (tea.Model, tea.Cmd) {
	var strategyFlag backtest.Strategy
	inputs := strings.Fields(input)
	strategy := inputs[0]

	switch strategy {
	case "momentum", "p":
		strategyFlag = backtest.Momentum
	case "mixed", "x":
		strategyFlag = backtest.Mixed
	case "mean-reversion", "r":
		strategyFlag = backtest.MeanReversion
	// add more strategies here

	default:
		m.Logs = append(m.Logs, fmt.Sprintf("Unknown backtest strategy: %q (try: momentum | mixed | mean-reversion)", strategy))
		return m, nil
	}

	m.Logs = append(m.Logs, fmt.Sprintf("Starting backtest with strategy %q...", strategy))
	m.Backtest = cliB.NewBacktestModel()
	m.Backtest.Strategy = strategyFlag
	m.Backtest.End = time.Now()

	convTime, _ := strconv.Atoi(inputs[1])
	delta := time.Duration(24*convTime) * time.Hour
	m.Backtest.Start = m.Backtest.End.Add(-delta)

	m.Backtest.N, _ = strconv.Atoi(inputs[2])
	m.Backtest.K, _ = strconv.Atoi(inputs[3])

	if m.Backtest.N <= m.Backtest.K || m.Backtest.N <= 0 || m.Backtest.K < 0 {
		m.Logs = append(m.Logs, fmt.Sprintf("Invalid n and k values: n=%d, k=%d (require n>k>=0)", m.Backtest.N, m.Backtest.K))
		return m, nil
	}

	var cmd tea.Cmd
	m.Backtest, cmd = m.Backtest.Init()
	m.Screen = screenBacktest
	return m, cmd
}
