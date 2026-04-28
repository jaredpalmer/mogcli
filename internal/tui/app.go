package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jaredpalmer/mogcli/internal/auth"
	"github.com/jaredpalmer/mogcli/internal/config"
	"github.com/jaredpalmer/mogcli/internal/graph"
)

// App is the main TUI application model.
type App struct {
	// Services
	profile     config.ProfileRecord
	authManager *auth.Manager
	graphClient *graph.Client

	// State
	currentView viewName
	width       int
	height      int
	quitting    bool
	err         error

	// Sub-models (views)
	dashboard *dashboardView
	mail      *mailView
	calendar  *calendarView
	files     *filesView
	sites     *sitesView
}

// viewName represents the current view.
type viewName string

const (
	viewDashboard viewName = "dashboard"
	viewMail     viewName = "mail"
	viewCalendar viewName = "calendar"
	viewFiles    viewName = "files"
	viewSites    viewName = "sharepoint"
)

// New creates a new TUI App.
func New(profile config.ProfileRecord, authManager *auth.Manager, graphClient *graph.Client) *App {
	return &App{
		profile:     profile,
		authManager: authManager,
		graphClient: graphClient,
		currentView: viewDashboard,
		dashboard:   newDashboardView(),
		mail:        newMailView(),
		calendar:    newCalendarView(),
		files:       newFilesView(),
		sites:       newSitesView(),
	}
}

// Init implements tea.Model.
func (a *App) Init() tea.Cmd {
	return tea.Batch(
		tea.EnterAltScreen,
		a.dashboard.Init(),
	)
}

// Update implements tea.Model.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			a.quitting = true
			return a, tea.Quit
		case "1", "d":
			a.currentView = viewDashboard
			return a, a.dashboard.Init()
		case "2", "m":
			a.currentView = viewMail
			return a, a.mail.Init()
		case "3", "c":
			a.currentView = viewCalendar
			return a, a.calendar.Init()
		case "4", "f":
			a.currentView = viewFiles
			return a, a.files.Init()
		case "5", "s":
			a.currentView = viewSites
			return a, a.sites.Init()
		}

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		// Update all views with new dimensions
		a.dashboard.SetSize(msg.Width, msg.Height-2) // Leave room for footer
		a.mail.SetSize(msg.Width, msg.Height-2)
		a.calendar.SetSize(msg.Width, msg.Height-2)
		a.files.SetSize(msg.Width, msg.Height-2)
		a.sites.SetSize(msg.Width, msg.Height-2)
		return a, nil

	case errorMsg:
		a.err = msg.err
		return a, nil
	}

	// Route messages to current view
	var cmd tea.Cmd
	switch a.currentView {
	case viewDashboard:
		a.dashboard, cmd = a.dashboard.Update(msg)
	case viewMail:
		a.mail, cmd = a.mail.Update(msg)
	case viewCalendar:
		a.calendar, cmd = a.calendar.Update(msg)
	case viewFiles:
		a.files, cmd = a.files.Update(msg)
	case viewSites:
		a.sites, cmd = a.sites.Update(msg)
	}

	return a, cmd
}

// View implements tea.Model.
func (a *App) View() string {
	if a.quitting {
		return "Goodbye!\n"
	}

	if a.err != nil {
		return fmt.Sprintf("Error: %v\n", a.err)
	}

	if a.width == 0 || a.height == 0 {
		return "Loading..."
	}

	var content string
	switch a.currentView {
	case viewDashboard:
		content = a.dashboard.View()
	case viewMail:
		content = a.mail.View()
	case viewCalendar:
		content = a.calendar.View()
	case viewFiles:
		content = a.files.View()
	case viewSites:
		content = a.sites.View()
	}

	// Combine view content with footer
	footer := a.renderFooter()
	return lipgloss.JoinVertical(lipgloss.Left, content, footer)
}

func (a *App) renderFooter() string {
	nav := []string{
		"[1/D] Dashboard",
		"[2/M] Mail",
		"[3/C] Calendar",
		"[4/F] Files",
		"[5/S] Sites",
		"[Q] Quit",
	}

	style := lipgloss.NewStyle().
		Background(lipgloss.Color("#3B82F6")).
		Foreground(lipgloss.Color("#FFFFFF")).
		Padding(0, 1)

	footer := style.Render(" " + nav[0] + " | " + nav[1] + " | " + nav[2] + " | " + nav[3] + " | " + nav[4] + " | " + nav[5])
	return footer
}

// errorMsg is a message type for errors.
type errorMsg struct {
	err error
}

// Run starts the TUI application.
func Run(profile config.ProfileRecord, authManager *auth.Manager, graphClient *graph.Client) error {
	app := New(profile, authManager, graphClient)
	p := tea.NewProgram(app, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("tui error: %w", err)
	}

	return nil
}
