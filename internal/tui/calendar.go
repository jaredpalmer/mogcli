package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// calendarView shows calendar events.
type calendarView struct {
	width  int
	height int
}

func newCalendarView() *calendarView {
	return &calendarView{}
}

func (c *calendarView) SetSize(width, height int) {
	c.width = width
	c.height = height
}

func (c *calendarView) Init() tea.Cmd {
	return nil
}

func (c *calendarView) Update(msg tea.Msg) (*calendarView, tea.Cmd) {
	return c, nil
}

func (c *calendarView) View() string {
	style := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("#3B82F6")).
		MarginLeft(2).
		MarginTop(1)

	return style.Render("Calendar View") + "\n\nCalendar view coming soon...\n\nUse '3' or 'c' from dashboard to access calendar."
}
