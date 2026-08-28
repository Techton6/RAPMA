package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"RAPMA/internal/data"
	"RAPMA/internal/theme"
)

// stockItem adapts a stockView to bubbles/list's list.Item interface so
// the full NGX universe (not just held/watched tickers) is searchable.
type stockItem struct {
	v stockView
}

func (i stockItem) Title() string {
	arrow := "·"
	if i.v.HasQuote {
		switch {
		case i.v.ChangePct > 0:
			arrow = "▲"
		case i.v.ChangePct < 0:
			arrow = "▼"
		default:
			arrow = "▬"
		}
	}
	return fmt.Sprintf("%-10s %s", i.v.Ticker, arrow)
}

func (i stockItem) Description() string {
	if !i.v.HasQuote {
		return i.v.Name + " · no live quote"
	}
	return fmt.Sprintf("%s · %s · %s", i.v.Name, data.FormatNaira(i.v.Price), signedPct(i.v.ChangePct))
}

// FilterValue drives the "/" filter — matches on ticker, name, or sector
// so e.g. typing "bank" surfaces every banking stock.
func (i stockItem) FilterValue() string {
	return i.v.Ticker + " " + i.v.Name + " " + i.v.Sector
}

// stockLookupModel is the "Stocks" screen: a filterable list of every
// known NGX ticker on the left, full detail for the highlighted ticker
// on the right.
type stockLookupModel struct {
	list     list.Model
	views    []stockView
	selected *stockView
	width    int
}

func newStockLookupModel() stockLookupModel {
	d := list.NewDefaultDelegate()
	d.Styles.SelectedTitle = d.Styles.SelectedTitle.Foreground(theme.Fg).BorderLeftForeground(theme.Green)
	d.Styles.SelectedDesc = d.Styles.SelectedDesc.Foreground(theme.Muted).BorderLeftForeground(theme.Green)
	d.Styles.NormalTitle = d.Styles.NormalTitle.Foreground(theme.Fg)
	d.Styles.NormalDesc = d.Styles.NormalDesc.Foreground(theme.Muted)
	d.SetHeight(2)

	l := list.New(nil, d, 0, 0)
	l.Title = "NGX Listed Stocks"
	l.Styles.Title = theme.PanelTitle
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetShowHelp(false)
	l.DisableQuitKeybindings()

	return stockLookupModel{list: l}
}

// SetViews refreshes the list from the latest snapshot every time a
// fetch completes, preserving the current selection by ticker so an
// in-flight refresh doesn't yank focus away from what the user is
// looking at.
func (m stockLookupModel) SetViews(views []stockView) stockLookupModel {
	m.views = views

	var prevTicker string
	if it, ok := m.list.SelectedItem().(stockItem); ok {
		prevTicker = it.v.Ticker
	}

	items := make([]list.Item, len(views))
	selectIdx := 0
	for i, v := range views {
		items[i] = stockItem{v: v}
		if v.Ticker == prevTicker {
			selectIdx = i
		}
	}
	m.list.SetItems(items)

	m.selected = nil
	if len(items) > 0 {
		m.list.Select(selectIdx)
		if it, ok := m.list.SelectedItem().(stockItem); ok {
			sv := it.v
			m.selected = &sv
		}
	}
	return m
}

func (m stockLookupModel) Resize(width, height int) stockLookupModel {
	m.width = width
	listWidth := width * 3 / 5
	if listWidth < 20 {
		listWidth = width
	}
	m.list.SetSize(listWidth, height)
	return m
}

// isTyping reports whether the "/" filter text field currently owns
// keyboard input. app.go checks this before routing digits/"q"/"r" to
// global navigation instead of the filter.
func (m stockLookupModel) isTyping() bool {
	return m.list.FilterState() == list.Filtering
}

func (m stockLookupModel) Update(msg tea.Msg) (stockLookupModel, tea.Cmd) {
	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	if it, ok := m.list.SelectedItem().(stockItem); ok {
		sv := it.v
		m.selected = &sv
	} else {
		m.selected = nil
	}
	return m, cmd
}

func (m stockLookupModel) View(width, height int) string {
	listWidth := width * 3 / 5
	if listWidth < 20 {
		listWidth = width
	}
	detailWidth := width - listWidth - 2
	if detailWidth < 0 {
		detailWidth = 0
	}

	listView := lipgloss.NewStyle().Width(listWidth).Render(m.list.View())
	if detailWidth == 0 {
		return listView
	}
	detail := m.renderDetail(detailWidth, height)
	return lipgloss.JoinHorizontal(lipgloss.Top, listView, " ", detail)
}

func (m stockLookupModel) renderDetail(width, height int) string {
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border).
		Padding(1, 2).
		Width(width).
		Height(maxInt(height-2, 0))

	if m.selected == nil {
		return panel.Render(theme.Label.Render("Select a stock to see full detail."))
	}
	v := *m.selected

	if !v.HasQuote {
		return panel.Render(lipgloss.JoinVertical(lipgloss.Left,
			theme.PanelTitle.Render(v.Ticker),
			theme.Value.Render(v.Name),
			theme.Label.Render(v.Sector),
			"",
			theme.Label.Render("No live quote available for this ticker right now."),
		))
	}

	lines := []string{
		theme.PanelTitle.Render(v.Ticker),
		theme.Value.Render(v.Name),
		theme.Label.Render(v.Sector),
		"",
		row("Price", theme.Value.Render(data.FormatNaira(v.Price))),
		row("Change", theme.GainLoss(v.ChangePct).Render(signedPct(v.ChangePct))),
	}
	return panel.Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}