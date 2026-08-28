package ui

import (
	"fmt"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"RAPMA/internal/data"
	"RAPMA/internal/theme"
)

// dashboardModel has no interactive state of its own — it's a computed
// summary view (FR-3.3) driven entirely by the stockViews passed into
// View each render, so it never goes stale relative to the latest
// snapshot the root model holds.
type dashboardModel struct{}

func newDashboardModel() dashboardModel { return dashboardModel{} }

func (m dashboardModel) Update(msg tea.Msg) (dashboardModel, tea.Cmd) {
	return m, nil
}

type sectorSlice struct {
	sector string
	value  float64
}

func (m dashboardModel) View(width, height int, views []stockView) string {
	panel := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(1, 2)

	var totalValue, totalCost, dayChangeValue float64
	sectorTotals := map[string]float64{}
	var missing []string

	for _, h := range data.Holdings {
		v, ok := findView(views, h.Ticker)
		if !ok || !v.HasQuote {
			missing = append(missing, h.Ticker)
			continue
		}
		cv := h.CurrentValue(data.Stock{Price: v.Price})
		totalValue += cv
		totalCost += h.CostBasis()
		dayChangeValue += h.Quantity * (v.Price - v.PrevClose)
		sectorTotals[v.Sector] += cv
	}
	totalGain := totalValue - totalCost
	totalGainPct := 0.0
	if totalCost != 0 {
		totalGainPct = (totalGain / totalCost) * 100
	}
	dayChangePct := 0.0
	if totalValue-dayChangeValue != 0 {
		dayChangePct = (dayChangeValue / (totalValue - dayChangeValue)) * 100
	}

	summaryLines := []string{
		theme.PanelTitle.Render("Portfolio Summary"),
		"",
		row("Total value", data.FormatNaira(totalValue)),
		row("Today", theme.GainLoss(dayChangeValue).Render(fmt.Sprintf("%s (%s)", signedNaira(dayChangeValue), signedPct(dayChangePct)))),
		row("Total gain/loss", theme.GainLoss(totalGain).Render(fmt.Sprintf("%s (%s)", signedNaira(totalGain), signedPct(totalGainPct)))),
		row("Holdings", fmt.Sprintf("%d positions", len(data.Holdings))),
	}
	if len(missing) > 0 {
		summaryLines = append(summaryLines, theme.Label.Render("No live quote for: "+strings.Join(missing, ", ")))
	}
	summaryPanel := panel.Width(width/2 - 2).Render(lipgloss.JoinVertical(lipgloss.Left, summaryLines...))

	// Sector allocation panel — descriptive, not a recommendation
	// (FR-5.1: "62% of your portfolio is in banking" is a fact, not a directive).
	var sectors []sectorSlice
	for sec, v := range sectorTotals {
		sectors = append(sectors, sectorSlice{sec, v})
	}
	sort.Slice(sectors, func(i, j int) bool { return sectors[i].value > sectors[j].value })

	var allocLines []string
	allocLines = append(allocLines, theme.PanelTitle.Render("Allocation by Sector"), "")
	maxBarWidth := 20
	for _, sec := range sectors {
		pct := 0.0
		if totalValue != 0 {
			pct = (sec.value / totalValue) * 100
		}
		barLen := int(pct / 100 * float64(maxBarWidth))
		bar := strings.Repeat("█", barLen) + strings.Repeat("░", maxBarWidth-barLen)
		flag := ""
		if pct >= 40 {
			flag = theme.Label.Render("concentrated")
		}
		line := fmt.Sprintf("%-20s %s %5.1f%% %s",
			truncate(sec.sector, 20),
			lipgloss.NewStyle().Foreground(theme.Green).Render(bar),
			pct, flag)
		allocLines = append(allocLines, line)
	}
	if len(sectors) == 0 {
		allocLines = append(allocLines, theme.Label.Render("No priced holdings yet."))
	}
	allocPanel := panel.Width(width/2 - 2).Render(lipgloss.JoinVertical(lipgloss.Left, allocLines...))

	top := lipgloss.JoinHorizontal(lipgloss.Top, summaryPanel, " ", allocPanel)

	// Today's movers across the full known universe, not just held
	// stocks — only ranks tickers that actually have a live/offline quote.
	priced := make([]stockView, 0, len(views))
	for _, v := range views {
		if v.HasQuote {
			priced = append(priced, v)
		}
	}
	sort.Slice(priced, func(i, j int) bool { return priced[i].ChangePct > priced[j].ChangePct })

	var moverLines []string
	moverLines = append(moverLines, theme.PanelTitle.Render("Today's Movers"), "")
	n := 5
	if len(priced) < n {
		n = len(priced)
	}
	for i := 0; i < n; i++ {
		v := priced[i]
		moverLines = append(moverLines, fmt.Sprintf("%-12s %10s  %s",
			v.Ticker, data.FormatNaira(v.Price),
			theme.GainLoss(v.ChangePct).Render(signedPct(v.ChangePct))))
	}
	if n == 0 {
		moverLines = append(moverLines, theme.Label.Render("No quotes available."))
	}
	moversPanel := panel.Width(width - 4).Render(lipgloss.JoinVertical(lipgloss.Left, moverLines...))

	hint := theme.Label.Render("Press 5 or tab to \"AI Chat\" to ask about anything on this screen.")

	return lipgloss.JoinVertical(lipgloss.Left, top, moversPanel, hint)
}

func row(label, value string) string {
	return fmt.Sprintf("%-16s %s", theme.Label.Render(label), value)
}

func signedNaira(v float64) string {
	if v >= 0 {
		return "+" + data.FormatNaira(v)
	}
	return data.FormatNaira(v)
}

func signedPct(v float64) string {
	if v >= 0 {
		return fmt.Sprintf("+%.2f%%", v)
	}
	return fmt.Sprintf("%.2f%%", v)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
