package ui

import (
	"RAPMA/internal/data"
	"RAPMA/internal/theme"
	"fmt"

	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)
type portfolioModel struct {
	table table.Model
	views []stockView 
}
func newPortfolioModel() portfolioModel {
	columns := []table.Column{
		{Title: "Ticker", Width: 11},
		{Title: "Qty", Width: 9},
		{Title: "Avg Cost", Width: 12},
		{Title: "Price", Width: 12},
		{Title: "Value", Width: 16},
		{Title: "Gain/Loss", Width: 16},
		{Title: "Gain/Loss %", Width: 12},
	}
	t := table.New(
		table.WithColumns(columns),
		table.WithFocused(true),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.BorderStyle(lipgloss.NormalBorder()).BorderForeground(theme.Border).BorderBottom(true).Bold(true).Foreground(theme.Amber)
	s.Selected = s.Selected.Foreground(lipgloss.Color("#0B1A14")).Background(theme.Green).Bold(true)
	t.SetStyles(s)
	return portfolioModel{table: t}
}
// portfolioRows recomputes every row from the current holdings + whatever
// the latest snapshot has priced. 
func portfolioRows(views []stockView) []table.Row {
	rows := make([]table.Row, 0, len(data.Holdings))
	for _, h := range data.Holdings {
		v, ok := findView(views, h.Ticker)
		if !ok || !v.HasQuote {
			rows = append(rows, table.Row{
				h.Ticker, fmt.Sprintf("%.0f", h.Quantity), data.FormatNaira(h.AvgCost),
				"—", "—", "—", "—",
			})
			continue
		}
		rows = append(rows, table.Row{
			h.Ticker,
			fmt.Sprintf("%.0f", h.Quantity),
			data.FormatNaira(h.AvgCost),
			data.FormatNaira(v.Price),
			data.FormatNaira(h.CurrentValue(data.Stock{Price: v.Price})),
			signedNaira(h.GainLoss(data.Stock{Price: v.Price})),
			signedPct(h.GainLossPct(data.Stock{Price: v.Price})),
		})
	}
	return rows
}
func (m portfolioModel) SetViews(views []stockView) portfolioModel {
	m.views = views
	m.table.SetRows(portfolioRows(views))
	return m
}

func (m portfolioModel) Resize(width, height int) portfolioModel {
	m.table.SetWidth(width)
	m.table.SetHeight(height - 4) 
	return m
}

func (m portfolioModel) Update(msg tea.Msg) (portfolioModel, tea.Cmd) {
	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}
func (m portfolioModel) View(width, height int) string {
	var totalValue, totalCost float64
	for _, h := range data.Holdings {
		if v, ok := findView(m.views, h.Ticker); ok && v.HasQuote {
			totalValue += h.CurrentValue(data.Stock{Price: v.Price})
			totalCost += h.CostBasis()
		}
	}
	gain := totalValue - totalCost
	gainPct := 0.0
	if totalCost != 0 {
		gainPct = (gain / totalCost) * 100
	}

	summary := fmt.Sprintf("Total: %s   Cost basis: %s   Gain/Loss: %s",
		theme.Value.Render(data.FormatNaira(totalValue)),
		theme.Label.Render(data.FormatNaira(totalCost)),
		theme.GainLoss(gain).Render(fmt.Sprintf("%s (%s)", signedNaira(gain), signedPct(gainPct))))

	return lipgloss.JoinVertical(lipgloss.Left,
		theme.ScreenTitle.Render("Portfolio"),
		lipgloss.NewStyle().Width(width-2).Render(m.table.View()),
		summary,
		theme.Label.Render("Manual entries only — no brokerage is connected. CSV import/export: not yet wired."),
	)
}