package cli

import "LlamaTrader/utils"

func (m LiveModel) View() string {
	s := utils.FmtBars()
	s += utils.FmtTitle("Llama Trader")
	s += utils.FmtBars()

	for _, l := range m.logs {
		s += l + "\n"
	}

	if !m.finished {
		s += "\nPress q to stop.\n"
	} else {
		s += "\n(press q or any key in the parent screen to go back)\n"
	}
	return s
}
