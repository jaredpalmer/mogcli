package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// filesView shows OneDrive file browser.
type filesView struct {
	width  int
	height int
}

func newFilesView() *filesView {
	return &filesView{}
}

func (f *filesView) SetSize(width, height int) {
	f.width = width
	f.height = height
}

func (f *filesView) Init() tea.Cmd {
	return nil
}

func (f *filesView) Update(msg tea.Msg) (*filesView, tea.Cmd) {
	return f, nil
}

func (f *filesView) View() string {
	style := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#3B82F6")).
		MarginLeft(2).
		MarginTop(1)

	return style.Render("Files View (OneDrive)") + "\n\nFile browser coming soon...\n\nUse '4' or 'f' from dashboard to access files."
}
