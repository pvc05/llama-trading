package cli

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

func (m LiveModel) Update(msg tea.Msg) (LiveModel, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			if !m.finished {
				m.finished = true
				m.logs = append(m.logs, "Stopping live session...")
				if m.cancel != nil {
					m.cancel()
				}
			}
			return m, nil
		}

	case liveResult:
		// liveResult with closed channel
		if msg.result == "§" {
			// live session over
			m.finished = true
			if msg.err != nil { // should not happen, record error
				m.err = msg.err
				m.logs = append(m.logs, fmt.Sprintf("Live session ended with error: %v", msg.err))
			} else {
				m.logs = append(m.logs, "Live session finished.")
			}
			return m, nil
		}
		// continue trading, add logs and wait for next trade log
		m.logs = append(m.logs, msg.result)
		return m, waitForTradeLogCmd(m.ch)

	}

	return m, nil
}
