package backtest

import "math"

func (p *PortfolioState) SetTargetPosition(target float64, bar Bar, pcfg PortfolioConfig) {
	delta := target - p.position
	if delta == 0 {
		// price is fair so no slippage needed, once again thanks to the RCM dude
		p.updateEquity(bar)
		return
	}

	// execution price with slippage
	px := applySlippage(bar.Close, delta, pcfg.Slippage)

	// cost = price * change of exposure
	cost := px * delta

	// if crossing positions, record a closing trade
	if p.position != 0 && target != p.position {
		pnl := (px - p.avgPrice) * p.position
		p.Trades = append(p.Trades, Trade{
			EntryTime: bar.Time,
			ExitTime:  bar.Time,
			EntryPx:   p.avgPrice,
			ExitPx:    px,
			Qty:       math.Abs(p.position),
			PnL:       pnl,
		})
	}

	// update cash
	p.cash -= cost

	// update position & avg price
	p.position = target
	p.avgPrice = px

	// update equity curve cause we are done w "corrections"
	p.updateEquity(bar)
}

func (p *PortfolioState) updateEquity(bar Bar) {
	equity := p.cash + p.position*bar.Close
	p.EquityCurve = append(p.EquityCurve, equity)
	p.Times = append(p.Times, bar.Time)
}

func applySlippage(price, delta, slippage float64) float64 {
	if delta > 0 {
		return price * (1 + slippage/10000) // ts seems arbitrary but idk seems to be defined like this everywhere
	}
	if delta < 0 {
		return price * (1 - slippage/10000)
	}
	// no change so no slippage, technically shouldn't reach here so PANIC
	panic("applySlippage called with zero delta")
}
