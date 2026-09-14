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
// CompanyInfo is identity/reference data for a listed security — name
// and sector alongside the ticker. Some vendors bundle this in with
// their price data; others (a pure quote feed) can't supply it at all.
type CompanyInfo struct {
	Ticker string
	Name   string
	Sector string
}

// CompanyDirectoryProvider is implemented by vendors whose data
// includes company name and sector alongside price — e.g. NGN
// Market's /companies endpoint. app.go checks for this optional
// capability at startup and requires it of the active provider, since
// there's currently no fallback path for a provider that can only
// supply bare ticker symbols.
type CompanyDirectoryProvider interface {
	FetchCompanies(ctx context.Context) ([]CompanyInfo, error)
}

// Provider fetches real quotes from an actual market-data vendor.
// There is intentionally no offline/mock implementation of this
// interface in this package — a failed fetch is reported as an error,
// never masked with fallback data.
type Provider interface {
	FetchQuotes(ctx context.Context, tickers []string) (Snapshot, error)

	// FetchTickers returns every currently-listed equity symbol the
	// vendor knows about. Not currently called by app.go directly
	// (which requires CompanyDirectoryProvider instead), but kept on
	// the interface for any future vendor that can only offer bare
	// symbols.
	FetchTickers(ctx context.Context) ([]string, error)
}