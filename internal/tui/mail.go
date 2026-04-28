package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// mailView shows mail list and preview.
type mailView struct {
	width  int
	height int
}

func newMailView() *mailView {
	return &mailView{}
}

func (m *mailView) SetSize(width, height int) {
	m.width = width
	m.height = height
}

func (m *mailView) Init() tea.Cmd {
	return nil
}

func (m *mailView) Update(msg tea.Msg) (*mailView, tea.Cmd) {
	return m, nil
}

func (m *mailView) View() string {
	style := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#3B82F6")).
		MarginLeft(2).
		MarginTop(1)

	return style.Render("Mail View") + "\n\nMail browser coming soon...\n\nUse '2' or 'm' from dashboard to access mail."
}
