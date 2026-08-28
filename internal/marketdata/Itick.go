package marketdata

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

const itickBaseURL = "https://api.itick.org"


type ITickProvider struct {
	Token          string
	HTTPClient     *http.Client
	MaxConcurrency int // requests in flight at once; keep low on a free-tier key
}

func NewITickProvider() (*ITickProvider, error) {
	token := os.Getenv("ITICK_API_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("ITICK_API_TOKEN is not set — register a free token at https://itick.org and export it before running RAPMA")
	}
	return &ITickProvider{
		Token:          token,
		HTTPClient:     &http.Client{Timeout: 10 * time.Second},
		MaxConcurrency: 5,
	}, nil
}

type itickQuoteResponse struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data struct {
		Symbol       string  `json:"s"`
		LastPrice    float64 `json:"ld"`
		Open         float64 `json:"o"`
		PrevClose    float64 `json:"p"`
		High         float64 `json:"h"`
		Low          float64 `json:"l"`
		TimestampMs  int64   `json:"t"`
		Volume       int64   `json:"v"`
		Turnover     float64 `json:"tu"`
		TradeStatus  int     `json:"ts"`
		ChangeAmount float64 `json:"ch"`
		ChangePct    float64 `json:"chp"`
	} `json:"data"`
}

// FetchQuotes requests one quote per ticker concurrently (bounded by
// MaxConcurrency). A single ticker failing — bad symbol, rate limit,
// timeout — is recorded in Snapshot.Failed and does not affect the
// others. The method itself only returns an error when every request
// failed, since a Snapshot with zero usable quotes isn't useful data.
func (p *ITickProvider) FetchQuotes(ctx context.Context, tickers []string) (Snapshot, error) {
	snap := Snapshot{
		Quotes:    make(map[string]Quote, len(tickers)),
		Failed:    make(map[string]error),
		FetchedAt: time.Now(),
	}
	if len(tickers) == 0 {
		return snap, nil
	}

	concurrency := p.MaxConcurrency
	if concurrency <= 0 {
		concurrency = 1
	}
	sem := make(chan struct{}, concurrency)

	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, ticker := range tickers {
		ticker := ticker
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			q, err := p.fetchOne(ctx, ticker)

			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				snap.Failed[ticker] = err
				return
			}
			snap.Quotes[ticker] = q
		}()
	}
	wg.Wait()

	if len(snap.Quotes) == 0 && len(tickers) > 0 {
		return snap, fmt.Errorf("all %d quote requests to iTick failed (e.g. %s: %v)", len(tickers), tickers[0], snap.Failed[tickers[0]])
	}
	return snap, nil
}

func (p *ITickProvider) fetchOne(ctx context.Context, ticker string) (Quote, error) {
	url := fmt.Sprintf("%s/stock/quote?region=NG&code=%s", itickBaseURL, ticker)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return Quote{}, fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("accept", "application/json")
	req.Header.Set("token", p.Token)

	resp, err := p.HTTPClient.Do(req)
	if err != nil {
		return Quote{}, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return Quote{}, fmt.Errorf("reading response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return Quote{}, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}

	var parsed itickQuoteResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return Quote{}, fmt.Errorf("decoding response: %w", err)
	}
	if parsed.Code != 0 {
		return Quote{}, fmt.Errorf("iTick error %d: %s", parsed.Code, parsed.Msg)
	}

	d := parsed.Data
	return Quote{
		Ticker:    ticker,
		Price:     d.LastPrice,
		PrevClose: d.PrevClose,
		Open:      d.Open,
		High:      d.High,
		Low:       d.Low,
		Volume:    d.Volume,
		ChangePct: d.ChangePct,
		AsOf:      time.UnixMilli(d.TimestampMs),
	}, nil
}