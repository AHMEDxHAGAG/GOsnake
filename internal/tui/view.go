// Package tui
package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func (m Model) View() tea.View {
	view := views.GameView(m.Snake, m.Apple, m.Board)
	v := tea.NewView(view)
	v.AltScreen = true
	v.WindowTitle = "GOsnake"
	return v
}
