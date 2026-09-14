package marketdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

const ngnMarketBaseURL = "https://api.ngnmarket.com/v1"

// NGNMarketProvider talks to the NGN Market API (ngnmarket.com) — a
// third-party service, not NGX itself — which wraps NGX data and,
// unlike NGX's own feed, bundles company name and sector together with
// price data in a single /companies endpoint. Prices on the free/paid
// tiers refresh every 20 minutes during NGX trading hours (coarser
// than NGX's own ~3-minute delay), which Quote.AsOf reflects via each
// record's last_updated timestamp.
type NGNMarketProvider struct {
	APIKey     string
	HTTPClient *http.Client
}

func NewNGNMarketProvider() (*NGNMarketProvider, error) {
	key := os.Getenv("NGNMARKET_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("NGNMARKET_API_KEY is not set — sign up at https://ngnmarket.com and generate a key (starts with ngm_live_) at https://ngnmarket.com/developer, then export it before running RAPMA")
	}
	return &NGNMarketProvider{
		APIKey:     key,
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
	}, nil
}

type ngnCompanyItem struct {
	Symbol              string  `json:"symbol"`
	Name                string  `json:"name"`
	Sector              string  `json:"sector"`
	SubSector           string  `json:"sub_sector"`
	Price               float64 `json:"price"`
	PrevClose           float64 `json:"prev_close"`
	DayHigh             float64 `json:"day_high"`
	DayLow              float64 `json:"day_low"`
	Volume              int64   `json:"volume"`
	MarketCap           float64 `json:"market_cap"`
	PriceChange         float64 `json:"price_change"`
	PriceChangePercent  float64 `json:"price_change_percent"`
	High52wk            float64 `json:"high52wk"`
	Low52wk             float64 `json:"low52wk"`
	LastUpdated         string  `json:"last_updated"`
}

type ngnCompaniesResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Data       []ngnCompanyItem `json:"data"`
		Pagination struct {
			Page       int `json:"page"`
			Limit      int `json:"limit"`
			Total      int `json:"total"`
			TotalPages int `json:"total_pages"`
		} `json:"pagination"`
	} `json:"data"`
	Error *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// fetchAllCompanies pages through /companies (max 200/page) until every
// listed company has been collected. NGX lists roughly 150 equities
// today, so this is normally a single request, but the loop doesn't
// assume that stays true.
func (p *NGNMarketProvider) fetchAllCompanies(ctx context.Context) ([]ngnCompanyItem, error) {
	var all []ngnCompanyItem
	page := 1
	for {
		reqURL := fmt.Sprintf("%s/companies?limit=200&page=%d", ngnMarketBaseURL, page)
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
		if err != nil {
			return nil, fmt.Errorf("building request: %w", err)
		}
		req.Header.Set("Authorization", "Bearer "+p.APIKey)
		req.Header.Set("accept", "application/json")

		resp, err := p.HTTPClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("request failed: %w", err)
		}
		body, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			return nil, fmt.Errorf("reading response: %w", err)
		}

		var parsed ngnCompaniesResponse
		if err := json.Unmarshal(body, &parsed); err != nil {
			return nil, fmt.Errorf("HTTP %d: decoding response: %w", resp.StatusCode, err)
		}
		if !parsed.Success {
			msg := "unknown error"
			if parsed.Error != nil {
				msg = parsed.Error.Message
			}
			return nil, fmt.Errorf("NGN Market API error: %s", msg)
		}

		all = append(all, parsed.Data.Data...)

		if len(parsed.Data.Data) == 0 || page >= parsed.Data.Pagination.TotalPages {
			break
		}
		page++
	}
	return all, nil
}

func (p *NGNMarketProvider) FetchQuotes(ctx context.Context, tickers []string) (Snapshot, error) {
	snap := Snapshot{
		Quotes:    make(map[string]Quote, len(tickers)),
		Failed:    make(map[string]error),
		FetchedAt: time.Now(),
	}
	if len(tickers) == 0 {
		return snap, nil
	}

	all, err := p.fetchAllCompanies(ctx)
	if err != nil {
		for _, t := range tickers {
			snap.Failed[t] = err
		}
		return snap, fmt.Errorf("fetching NGN Market company data: %w", err)
	}

	byTicker := make(map[string]ngnCompanyItem, len(all))
	for _, c := range all {
		byTicker[c.Symbol] = c
	}

	for _, ticker := range tickers {
		c, ok := byTicker[ticker]
		if !ok {
			snap.Failed[ticker] = fmt.Errorf("no data returned by NGN Market for %q", ticker)
			continue
		}
		asOf, _ := time.Parse(time.RFC3339Nano, c.LastUpdated)
		snap.Quotes[ticker] = Quote{
			Ticker:    ticker,
			Price:     c.Price,
			PrevClose: c.PrevClose,
			High:      c.DayHigh,
			Low:       c.DayLow,
			Volume:    c.Volume,
			ChangePct: c.PriceChangePercent,
			AsOf:      asOf,
		}
	}

	if len(snap.Quotes) == 0 {
		return snap, fmt.Errorf("all %d quote requests to NGN Market failed (e.g. %s: %v)", len(tickers), tickers[0], snap.Failed[tickers[0]])
	}
	return snap, nil
}

// FetchTickers satisfies Provider in case a future ticker-only vendor
// is added, but app.go prefers FetchCompanies below (see
// CompanyDirectoryProvider), which gets name/sector for free.
func (p *NGNMarketProvider) FetchTickers(ctx context.Context) ([]string, error) {
	all, err := p.fetchAllCompanies(ctx)
	if err != nil {
		return nil, err
	}
	tickers := make([]string, 0, len(all))
	for _, c := range all {
		tickers = append(tickers, c.Symbol)
	}
	return tickers, nil
}

// FetchCompanies implements CompanyDirectoryProvider: unlike NGX's raw
// feed, NGN Market's /companies response already carries name and
// sector, so Universe can be seeded with real data instead of a
// hand-maintained lookup table.
func (p *NGNMarketProvider) FetchCompanies(ctx context.Context) ([]CompanyInfo, error) {
	all, err := p.fetchAllCompanies(ctx)
	if err != nil {
		return nil, err
	}
	companies := make([]CompanyInfo, 0, len(all))
	for _, c := range all {
		companies = append(companies, CompanyInfo{Ticker: c.Symbol, Name: c.Name, Sector: c.Sector})
	}
	return companies, nil
}