package cli

import "LlamaTrader/utils"

func (m BaseModel) View() string {
	switch m.Screen {
	case screenMain:
		return m.viewMain()
	case screenLive:
		return m.Live.View()
	case screenBacktest:
		return m.Backtest.View()
	default:
		return "unknown screen"
	}
}

func (m BaseModel) viewMain() string {
	s := utils.FmtBars()
	s += utils.FmtTitle("Llama Trader")
	s += utils.FmtBars()

	s += "Commands: trade | backtest | quit\n"
	for _, log := range m.Logs {
		s += log + "\n"
	}
	s += "> " + m.Input + "\n"
	return s
}
