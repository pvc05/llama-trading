package cli

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

func (m BacktestModel) Update(msg tea.Msg) (BacktestModel, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "enter":
			m.finished = true
			return m, nil
		}

	case backtestResult:
		if msg.result == "§" {
			m.output = fmt.Sprintf("Backtest error: %v\n\nPress q or Enter to return.", msg.err)
			return m, nil
		}
		m.logs = append(m.logs, msg.result)
		return m, waitForBacktest(m.ch)
	}

	return m, nil
}
