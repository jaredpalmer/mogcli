package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// dashboardView is the main dashboard showing summaries.
type dashboardView struct {
	width  int
	height int
}

func newDashboardView() *dashboardView {
	return &dashboardView{}
}

func (d *dashboardView) SetSize(width, height int) {
	d.width = width
	d.height = height
}

func (d *dashboardView) Init() tea.Cmd {
	return nil
}

func (d *dashboardView) Update(msg tea.Msg) (*dashboardView, tea.Cmd) {
	return d, nil
}

func (d *dashboardView) View() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#3B82F6")).
		MarginLeft(2).
		MarginTop(1)

	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#6B7280")).
		Padding(1).
		Width(40).
		Height(8)

	title := titleStyle.Render("M365 Dashboard")

	// Welcome box
	welcome := boxStyle.Render("Welcome to mogcli TUI\n\nUse keyboard shortcuts to navigate:\n• 1/D: Dashboard\n• 2/M: Mail\n• 3/C: Calendar\n• 4/F: Files\n• 5/S: SharePoint")

	return lipgloss.JoinVertical(lipgloss.Left, title, "", welcome)
}
