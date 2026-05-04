package cli

import "LlamaTrader/utils"

func (m BacktestModel) View() string {
	s := utils.FmtBars()
	s += utils.FmtTitle("Llama Trader")
	s += utils.FmtBars()
	s += "Running backtest on selected strategy\n"
	s += "Press q or Enter to cancel\n"

	if m.finished {
		s += m.output + "\n"
	} else {
		for _, l := range m.logs {
			s += l + "\n"
		}
	}
	return s
}
