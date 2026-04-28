package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// sitesView shows SharePoint site browser.
type sitesView struct {
	width  int
	height int
}

func newSitesView() *sitesView {
	return &sitesView{}
}

func (s *sitesView) SetSize(width, height int) {
	s.width = width
	s.height = height
}

func (s *sitesView) Init() tea.Cmd {
	return nil
}

func (s *sitesView) Update(msg tea.Msg) (*sitesView, tea.Cmd) {
	return s, nil
}

func (s *sitesView) View() string {
	style := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#3B82F6")).
		MarginLeft(2).
		MarginTop(1)

	return style.Render("SharePoint Sites View") + "\n\nSharePoint site browser coming soon...\n\nUse '5' or 's' from dashboard to access SharePoint sites."
}
