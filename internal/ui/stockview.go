package ui

import (
	"RAPMA/internal/data"
	"RAPMA/internal/marketdata"
)

// stockView pairs a stock's static identity (ticker/name/sector) with
// whatever the latest real fetch returned for it. HasQuote is false when
// the ticker is known but the current snapshot has no price for it —
// callers must check it before trusting Price/PrevClose/ChangePct rather
// than assuming a zero value means "flat" or "unchanged".
type stockView struct {
	data.StockRef
	Price     float64
	PrevClose float64
	ChangePct float64
	HasQuote  bool
}

func findView(views []stockView, ticker string) (stockView, bool) {
	for _, v := range views {
		if v.Ticker == ticker {
			return v, true
		}
	}
	return stockView{}, false
}
func buildViews(snap marketdata.Snapshot) []stockView {
	refs := make([]data.StockRef, 0, len(data.Universe))
	seen := make(map[string]bool, len(data.Universe))
	for _, r := range data.Universe {
		refs = append(refs, r)
		seen[r.Ticker] = true
	}
	for _, h := range data.Holdings {
		if !seen[h.Ticker] {
			refs = append(refs, data.StockRef{Ticker: h.Ticker})
			seen[h.Ticker] = true
		}
	}
	for _, t := range data.MyWatchlist {
		if !seen[t] {
			refs = append(refs, data.StockRef{Ticker: t})
			seen[t] = true
		}
	}
	for ticker := range snap.Quotes {
		if !seen[ticker] {
			refs = append(refs, data.StockRef{Ticker: ticker})
		}
	}

	views := make([]stockView, 0, len(refs))
	for _, ref := range refs {
		q, ok := snap.Quotes[ref.Ticker]
		views = append(views, stockView{
			StockRef:  ref,
			Price:     q.Price,
			PrevClose: q.PrevClose,
			ChangePct: q.ChangePct,
			HasQuote:  ok,
		})
	}
	return views
}
