package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"RAPMA/internal/data"
	"RAPMA/internal/theme"
)

// watchlistModel is the "Watchlist" screen: tickers the user wants to
// keep an eye on without actually holding a position. Same read-only,
// no-live-data-fabrication rule as portfolio.go — a ticker with no
// current quote shows dashes, never a stale or guessed price.
type watchlistModel struct {
	table table.Model
	views []stockView
}

func newWatchlistModel() watchlistModel {
	columns := []table.Column{
		{Title: "Ticker", Width: 11},
		{Title: "Name", Width: 22},
		{Title: "Sector", Width: 16},
		{Title: "Price", Width: 14},
		{Title: "Day Chg", Width: 14},
		{Title: "Day Chg %", Width: 12},
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.BorderStyle(lipgloss.NormalBorder()).BorderForeground(theme.Border).BorderBottom(true).Bold(true).Foreground(theme.Amber)
	s.Selected = s.Selected.Foreground(lipgloss.Color("#0B1A14")).Background(theme.Green).Bold(true)
	t.SetStyles(s)
	return watchlistModel{table: t}
}

// watchlistRows recomputes every row from data.MyWatchlist + whatever the
// latest snapshot has priced, mirroring portfolioRows in portfolio.go.
func watchlistRows(views []stockView) []table.Row {
	rows := make([]table.Row, 0, len(data.MyWatchlist))
	for _, ticker := range data.MyWatchlist {
		v, ok := findView(views, ticker)
		if !ok || !v.HasQuote {
			rows = append(rows, table.Row{ticker, "—", "—", "—", "—", "—"})
			continue
		}

		dayChange := v.Price - v.PrevClose

		rows = append(rows, table.Row{
			v.Ticker,
			truncate(v.Name, 22),
			truncate(v.Sector, 16),
			data.FormatNaira(v.Price),
			signedNaira(dayChange),
			signedPct(v.ChangePct),
		})
	}
	return rows
}

func (m watchlistModel) SetViews(views []stockView) watchlistModel {
	m.views = views
	m.table.SetRows(watchlistRows(views))
	return m
}

func (m watchlistModel) Resize(width, height int) watchlistModel {
	m.table.SetWidth(width)
	m.table.SetHeight(height - 4)
	return m
}

func (m watchlistModel) Update(msg tea.Msg) (watchlistModel, tea.Cmd) {
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m watchlistModel) View(width, height int) string {
	tracked := len(data.MyWatchlist)
	priced := 0
	for _, t := range data.MyWatchlist {
		if v, ok := findView(m.views, t); ok && v.HasQuote {
			priced++
		}
	}
	summary := fmt.Sprintf("Tracking %d ticker(s) · %d with a live quote right now", tracked, priced)

	return lipgloss.JoinVertical(lipgloss.Left,
		theme.ScreenTitle.Render("Watchlist"),
		lipgloss.NewStyle().Width(width-2).Render(m.table.View()),
		theme.Label.Render(summary),
		theme.Label.Render("Edit data.MyWatchlist to add or remove tickers — no add/remove UI yet."),
	)
}