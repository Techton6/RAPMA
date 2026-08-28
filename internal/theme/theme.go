package theme

import "github.com/charmbracelet/lipgloss"

var (
	Green      = lipgloss.Color("#00A86B") // primary — NGX-inspired jade green
	GreenDim   = lipgloss.Color("#0B5E3F")
	Amber      = lipgloss.Color("#E8B33D") // accent — highlights, selection
	Positive   = lipgloss.Color("#3DDC84") // gains
	Negative   = lipgloss.Color("#E5484D") // losses
	Muted      = lipgloss.Color("#7A8699")
	Fg         = lipgloss.Color("#ECEFF4")
	Border     = lipgloss.Color("#3A3F4B")
	BorderSoft = lipgloss.Color("#262B33")
)

var (
	AppTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Green).
			Padding(0, 1)

	TabBar = lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(BorderSoft).
		BorderBottom(true)

	TabActive = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#0B1A14")).
			Background(Green).
			Padding(0, 2)
	TabInactive = lipgloss.NewStyle().
			Foreground(Muted).
			Padding(0, 2)
	ScreenTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Fg).
			Padding(0, 1)
	PanelTitle = lipgloss.NewStyle().
			Bold(true).
			Foreground(Amber)
	Label = lipgloss.NewStyle().
		Foreground(Muted)
	Value = lipgloss.NewStyle().
		Foreground(Fg).
		Bold(true)
    Footer = lipgloss.NewStyle().
	         Foreground(lipgloss.Color("#0B1A14")).
			 Background(Amber).
			 Padding(0, 1).
			 Bold(true)

)
func GainLoss(v float64) lipgloss.Style {
	switch {
	case v > 0:
		return lipgloss.NewStyle().Foreground(Positive)
	case v < 0:
		return lipgloss.NewStyle().Foreground(Negative)
	default:
		return lipgloss.NewStyle().Foreground(Muted)
	}
}
