package backtest

type Strategy int
type Side int

// Which SIDE the trade is leaning towards
// is it flat (do nothing), long (buy) or short (sell)
const (
	SideFlat Side = iota
	SideLong
	SideShort
)

const (
	Momentum Strategy = iota
	Mixed
	MeanReversion
)
