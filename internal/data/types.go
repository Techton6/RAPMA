package data

import "fmt"

// Stock is a single NGX-listed security snapshot.
type Stock struct {
	Ticker      string
	Name        string
	Sector      string
	Price       float64 // NGN
	PrevClose   float64
	DayHigh     float64
	DayLow      float64
	WeekHigh52  float64
	WeekLow52   float64
	Volume      int64
	PE          float64
	EPS         float64
	DivYieldPct float64
	MarketCapBn float64 // ₦ billions
	AsOf        string  // freshness label, e.g. "15-min delayed · 14:32 WAT"
}

// StockRef identifies a stock independently of its latest quote.
type StockRef struct {
	Ticker string
	Name   string
	Sector string
}

// Holding is a self-reported position the user entered manually.
type Holding struct {
	Ticker       string
	Quantity     float64
	AvgCost      float64 // NGN per share, what the user says they paid
	DateAcquired string
	Note         string
}

// Holdings contains the user's manually entered portfolio positions.
var Holdings []Holding

// Universe contains the known stocks available for lookup.
var Universe []StockRef

// MyWatchlist contains tickers the user wants to track without holding.
var MyWatchlist []string

// TrackedTickers returns the unique tickers needed for market-data requests.
func TrackedTickers() []string {
	tickers := make([]string, 0, len(Universe)+len(Holdings)+len(MyWatchlist))
	seen := make(map[string]struct{}, cap(tickers))
	add := func(ticker string) {
		if _, ok := seen[ticker]; ok || ticker == "" {
			return
		}
		seen[ticker] = struct{}{}
		tickers = append(tickers, ticker)
	}
	for _, stock := range Universe {
		add(stock.Ticker)
	}
	for _, holding := range Holdings {
		add(holding.Ticker)
	}
	for _, ticker := range MyWatchlist {
		add(ticker)
	}
	return tickers
}

func (s Stock) DayChange() float64 {
	return s.Price - s.PrevClose
}

func (s Stock) DayChangePct() float64 {
	if s.PrevClose == 0 {
		return 0
	}
	return (s.DayChange() / s.PrevClose) * 100
}

func (h Holding) CurrentValue(s Stock) float64 {
	return h.Quantity * s.Price
}
func (h Holding) CostBasis() float64 {
	return h.Quantity * h.AvgCost
}

func (h Holding) GainLoss(s Stock) float64 {
	return h.CurrentValue(s) - h.CostBasis()
}

func (h Holding) GainLossPct(s Stock) float64 {
	basis := h.CostBasis()
	if basis == 0 {
		return 0
	}
	return (h.GainLoss(s) / basis) * 100
}

// FormatNaira renders a NGN amount with thousands separators, e.g. 1234567.8 -> "₦1,234,567.80".
func FormatNaira(v float64) string {
	neg := v < 0
	if neg {
		v = -v
	}
	whole := int64(v)
	frac := int64((v-float64(whole))*100 + 0.5)
	s := fmt.Sprintf("%d", whole)
	var out []byte
	for i, c := range []byte(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, c)
	}
	sign := ""
	if neg {
		sign = "-"
	}
	return fmt.Sprintf("%s₦%s.%02d", sign, out, frac)
}
