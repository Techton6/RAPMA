package ui

import (
	"context"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"RAPMA/internal/data"
	"RAPMA/internal/marketdata"
	"RAPMA/internal/theme"
)

type screen int

const (
	screenDashboard screen = iota
	screenStocks
	screenPortfolio
	screenWatchlist
	screenChat
	screenLearn
	screenSettings
	screenCount
)

var screenNames = [screenCount]string{
	screenDashboard: "Dashboard",
	screenStocks:    "Stocks",
	screenPortfolio: "Portfolio",
	screenWatchlist: "Watchlist",
	screenChat:      "AI Chat",
	screenLearn:     "Learn",
	screenSettings:  "Settings",
}

var needsMarketData = map[screen]bool{
	screenDashboard: true,
	screenStocks:    true,
	screenPortfolio: true,
	screenWatchlist: true,
}

type keyMap struct {
	NextScreen key.Binding
	PrevScreen key.Binding
	Quit       key.Binding
	Refresh    key.Binding
}

var keys = keyMap{
	NextScreen: key.NewBinding(key.WithKeys("tab")),
	PrevScreen: key.NewBinding(key.WithKeys("shift+tab")),
	Quit:       key.NewBinding(key.WithKeys("ctrl+c")),
	Refresh:    key.NewBinding(key.WithKeys("r")),
}


type snapshotResultMsg struct {
	snap marketdata.Snapshot
	err  error
}

// universeResultMsg carries the company list discoverUniverse found —
// ticker, name, and sector all supplied live by the provider — used to
// (re)populate data.Universe before the first quote fetch.
type universeResultMsg struct {
	refs []data.StockRef
	err  error
}

func fetchQuotes(provider marketdata.Provider, tickers []string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		snap, err := provider.FetchQuotes(ctx, tickers)
		return snapshotResultMsg{snap: snap, err: err}
	}
}

// discoverUniverse asks the provider which equities actually exist
// right now, rather than relying on a hand-maintained list. It runs
// once at startup, before the first quote fetch, since FetchQuotes
// needs data.TrackedTickers() to be populated to have anything to ask
// for.
//
// This requires the provider to be a CompanyDirectoryProvider (real
// name/sector, not just prices) — true of NGN Market, the only
// provider currently wired into New(). If a future provider can't
// supply that, this is the place to reintroduce a FetchTickers +
// static-label fallback rather than failing outright.
func discoverUniverse(provider marketdata.Provider) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()

		rich, ok := provider.(marketdata.CompanyDirectoryProvider)
		if !ok {
			return universeResultMsg{err: fmt.Errorf("the configured market data provider doesn't support company/ticker discovery")}
		}
		companies, err := rich.FetchCompanies(ctx)
		if err != nil {
			return universeResultMsg{err: err}
		}
		refs := make([]data.StockRef, 0, len(companies))
		for _, c := range companies {
			refs = append(refs, data.StockRef{Ticker: c.Ticker, Name: c.Name, Sector: c.Sector})
		}
		return universeResultMsg{refs: refs}
	}
}

// Model is the root application model.
type Model struct {
	active        screen
	width, height int

	provider marketdata.Provider
	initErr  error 

	discovering bool  // true while the live ticker list is being fetched from NGX, before any quotes exist to fetch
	universeErr error // set if ticker discovery itself failed — a harder blocker than a partial quote fetch failure

	snapshot   marketdata.Snapshot
	fetchErr   error 
	loading    bool  
	refreshing bool  

	dashboard dashboardModel
	stocks    stockLookupModel
	portfolio portfolioModel
	watchlist watchlistModel
	//chat      chatModel
	//learn     learnModel
	settings  settingsModel
}

func New() Model {
	provider, err := marketdata.NewNGNMarketProvider()
	return Model{
		provider:    provider,
		initErr:     err,
		discovering: err == nil,
		dashboard:   newDashboardModel(),
		stocks:    newStockLookupModel(),
		portfolio: newPortfolioModel(),
		watchlist: newWatchlistModel(),
		//chat:      newChatModel(),
		//learn:     newLearnModel(),
		settings:  newSettingsModel(),
	}
}

func (m Model) Init() tea.Cmd {
	if m.initErr != nil {
		return nil
	}
	return discoverUniverse(m.provider)
}

// contentSize returns the height available to the active screen after
// reserving space for the tab bar and footer.
func (m Model) contentSize() (int, int) {
	const chrome = 4 
	h := m.height - chrome
	if h < 0 {
		h = 0
	}
	return m.width, h
}

func (m Model) applySnapshot(snap marketdata.Snapshot, err error) Model {
	m.snapshot = snap
	m.fetchErr = err
	m.loading = false
	m.refreshing = false
	views := buildViews(snap)
	m.stocks = m.stocks.SetViews(views)
	m.portfolio = m.portfolio.SetViews(views)
	m.watchlist = m.watchlist.SetViews(views)
	return m
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case universeResultMsg:
		m.discovering = false
		if msg.err != nil {
			m.universeErr = msg.err
			return m, nil
		}
		data.SeedUniverseFull(msg.refs)
		m.loading = true
		return m, fetchQuotes(m.provider, data.TrackedTickers())

	case snapshotResultMsg:
		m = m.applySnapshot(msg.snap, msg.err)
		return m, nil

	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		w, h := m.contentSize()
		m.stocks = m.stocks.Resize(w, h)
		m.portfolio = m.portfolio.Resize(w, h)
		m.watchlist = m.watchlist.Resize(w, h)
		//m.learn = m.learn.Resize(w, h)
		return m, nil

	case tea.KeyMsg:
		if m.active == screenStocks && m.stocks.isTyping() {
			break
		}

		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
		case key.Matches(msg, keys.NextScreen):
			m.active = (m.active + 1) % screenCount
			return m, nil
		case key.Matches(msg, keys.PrevScreen):
			m.active = (m.active - 1 + screenCount) % screenCount
			return m, nil
		case key.Matches(msg, keys.Refresh):
			if m.provider == nil || m.discovering {
				return m, nil
			}
			if m.universeErr != nil {
				m.universeErr = nil
				m.discovering = true
				return m, discoverUniverse(m.provider)
			}
			if !m.loading && !m.refreshing {
				m.refreshing = true
				return m, fetchQuotes(m.provider, data.TrackedTickers())
			}
			return m, nil
		}

		switch msg.String() {
		case "q", "esc":
			return m, tea.Quit
		case "1", "2", "3", "4", "5", "6", "7":
			idx := int(msg.String()[0] - '1')
			if screen(idx) < screenCount {
				m.active = screen(idx)
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	switch m.active {
	case screenDashboard:
		m.dashboard, cmd = m.dashboard.Update(msg)
	case screenStocks:
		m.stocks, cmd = m.stocks.Update(msg)
	case screenPortfolio:
		m.portfolio, cmd = m.portfolio.Update(msg)
	case screenWatchlist:
		m.watchlist, cmd = m.watchlist.Update(msg)
	case screenChat:
		//m.chat, cmd = m.chat.Update(msg)
	case screenLearn:
		//m.learn, cmd = m.learn.Update(msg)
	case screenSettings:
		m.settings, cmd = m.settings.Update(msg)
	}
	return m, cmd
}

func (m Model) View() string {
	if m.width == 0 {
		return "starting…"
	}

	tabs := make([]string, screenCount)
	for i := screen(0); i < screenCount; i++ {
		label := screenNames[i]
		if i == m.active {
			tabs[i] = theme.TabActive.Render(label)
		} else {
			tabs[i] = theme.TabInactive.Render(label)
		}
	}
	tabBar := theme.TabBar.Width(m.width).Render(lipgloss.JoinHorizontal(lipgloss.Top, tabs...))

	_, h := m.contentSize()
	var body string
	switch {
	case m.initErr != nil:
		body = renderConfigError(m.width, h, m.initErr)
	case m.universeErr != nil:
		body = renderConfigError(m.width, h, fmt.Errorf("couldn't get the list of NGX-listed tickers: %w", m.universeErr))
	case m.discovering && needsMarketData[m.active]:
		body = renderLoadingMsg(m.width, h, "Discovering NGX-listed tickers…")
	case m.loading && needsMarketData[m.active]:
		body = renderLoadingMsg(m.width, h, "Fetching live NGX prices…")
	default:
		views := buildViews(m.snapshot)
		switch m.active {
		case screenDashboard:
			body = m.dashboard.View(m.width, h, views)
		case screenStocks:
			body = m.stocks.View(m.width, h)
		case screenPortfolio:
			body = m.portfolio.View(m.width, h)
		case screenWatchlist:
			body = m.watchlist.View(m.width, h)
		case screenChat:
			//body = m.chat.View(m.width, h)
		case screenLearn:
			//body = m.learn.View(m.width, h)
		case screenSettings:
			body = m.settings.View(m.width, h)
		}
	}

	footer := theme.Footer.Render(footerHint(m.active) + "  " + m.freshnessBadge())

	return lipgloss.JoinVertical(lipgloss.Left, tabBar, body, footer)
}

func renderLoadingMsg(width, height int, msg string) string {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Border).
		Padding(1, 2).
		Width(maxInt(width-2, 0)).
		Height(maxInt(height-2, 0))
	return box.Render(theme.Label.Render(msg))
}


func renderConfigError(width, height int, err error) string {
	box := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.Negative).
		Padding(1, 2).
		Width(maxInt(width-2, 0)).
		Height(maxInt(height-2, 0))
	body := lipgloss.JoinVertical(lipgloss.Left,
		theme.PanelTitle.Render("Market data isn't configured"),
		"",
		theme.Label.Render(err.Error()),
		"",
		theme.Label.Render("No offline or demo data is shown — set the token and restart."),
	)
	return box.Render(body)
}

// freshnessBadge is the always-visible indicator of exactly where the
// numbers on screen came from and how old they are — never silently
// implying live data when it isn't.
func (m Model) freshnessBadge() string {
	if m.initErr != nil {
		return lipgloss.NewStyle().Foreground(theme.Negative).Render("● NOT CONFIGURED")
	}
	if m.universeErr != nil {
		return lipgloss.NewStyle().Foreground(theme.Negative).Render("● NO DATA") +
			theme.Label.Render(" — "+m.universeErr.Error()+" · r: retry")
	}
	if m.discovering {
		return theme.Label.Render("● discovering tickers…")
	}
	if m.loading {
		return theme.Label.Render("● fetching…")
	}
	if m.refreshing {
		return theme.Label.Render("● refreshing…")
	}

	ok := len(m.snapshot.Quotes)
	failed := len(m.snapshot.Failed)
	asOf := m.snapshot.FetchedAt.Format("15:04:05")

	if ok == 0 {
		msg := "no live quotes"
		if m.fetchErr != nil {
			msg = m.fetchErr.Error()
		}
		return lipgloss.NewStyle().Foreground(theme.Negative).Render("● NO DATA") +
			theme.Label.Render(" — "+msg+" · r: retry")
	}
	if failed > 0 {
		return lipgloss.NewStyle().Foreground(theme.Amber).Render("● PARTIAL") +
			theme.Label.Render(fmt.Sprintf(" %d priced, %d failed · as of %s · r: refresh", ok, failed, asOf))
	}
	return lipgloss.NewStyle().Foreground(theme.Positive).Render("● LIVE") +
		theme.Label.Render(fmt.Sprintf(" %d priced · as of %s · r: refresh", ok, asOf))
}

func footerHint(s screen) string {
	base := "tab/shift+tab or 1-7: switch screen · q: quit"
	switch s {
	case screenStocks:
		return "↑/↓: browse · /: filter · " + base
	case screenPortfolio, screenWatchlist:
		return "↑/↓: browse · " + base
	default:
		return base
	}
}