package marketdata

import(
	"context"
	"time"
)
type Quote struct {
	Ticker    string
	Price     float64
	PrevClose float64
	Open      float64
	High      float64
	Low       float64
	Volume    int64
	ChangePct float64
	AsOf      time.Time 
}

type Snapshot struct {
	Quotes    map[string]Quote
	Failed    map[string]error
	FetchedAt time.Time
}
// Provider fetches real quotes from an actual market-data vendor.
// There is intentionally no offline/mock implementation of this
// interface in this package — a failed fetch is reported as an error,
// never masked with fallback data.
type Provider interface {
	FetchQuotes(ctx context.Context, tickers []string) (Snapshot, error)
}
