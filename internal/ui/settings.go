package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"RAPMA/internal/theme"
)


type settingItem struct {
	label   string
	help    string
	values  []string
	current int
}

func (s settingItem) Value() string { return s.values[s.current] }


type settingsModel struct {
	items    []settingItem
	selected int
}

func newSettingsModel() settingsModel {
	return settingsModel{
		items: []settingItem{
			{
				label:  "Data source",
				help:   "Live NGX provider used by the price fetcher.",
				values: []string{"NGX Price List "},
			},
			{
				label:  "Auto-refresh",
				help:   "How often to silently re-fetch quotes in the background. Manual is the only wired mode today — press r to refresh by hand.",
				values: []string{"Manual (press r)", "Every 60s", "Every 5m"},
			},
			{
				label:  "Naira formatting",
				help:   "How prices are displayed across the app.",
				values: []string{"₦1,234,567.80", "₦1.23M"},
			},
			{
				label:  "Theme",
				help:   "Color palette for the whole app.",
				values: []string{"NGX Jade (default)"},
			},
		},
	}
}

func (m settingsModel) Update(msg tea.Msg) (settingsModel, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	switch keyMsg.String() {
	case "up", "k":
		if m.selected > 0 {
			m.selected--
		}
	case "down", "j":
		if m.selected < len(m.items)-1 {
			m.selected++
		}
	case "left", "h":
		it := &m.items[m.selected]
		it.current = (it.current - 1 + len(it.values)) % len(it.values)
	case "right", "l", "enter", " ":
		it := &m.items[m.selected]
		it.current = (it.current + 1) % len(it.values)
	}
	return m, nil
}

func (m settingsModel) View(width, height int) string {
	panelWidth := width - 4
	if panelWidth < 0 {
		panelWidth = width
	}
	panel := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border).
		Padding(1, 2).
		Width(panelWidth)

	var lines []string
	for i, it := range m.items {
		marker := "  "
		labelStyle := theme.Label
		if i == m.selected {
			marker = theme.PanelTitle.Render("▸ ")
			labelStyle = theme.Value
		}
		line := marker + labelStyle.Render(fmt.Sprintf("%-18s", it.label)) + "  " + theme.Value.Render(it.Value())
		lines = append(lines, line)
		if i == m.selected {
			lines = append(lines, "    "+theme.Label.Render(it.help), "")
		}
	}
	lines = append(lines, theme.Label.Render("↑/↓: select · ←/→ or enter: change value · settings are session-only for now"))

	return lipgloss.JoinVertical(lipgloss.Left,
		theme.ScreenTitle.Render("Settings"),
		panel.Render(lipgloss.JoinVertical(lipgloss.Left, lines...)),
	)
}