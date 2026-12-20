// Package tui
package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func (m Model) View() tea.View {
	var view string
	switch m.Page {
	case views.Landing:
		view = views.LandingView(m.Board, m.Mode)
	case views.Game:
		view = views.GameView(m.Snake, m.Apple, m.Board)
	case views.Pause:
		view = views.MessageView(m.Snake, m.Apple, m.Board, "Paused")
	case views.Unplayable:
		view = views.MessageView(m.Snake, m.Apple, m.Board, "Restore The Original Panel Size; Cant Chaneg The Panel Size While Playing")
	case views.Lose:
	case views.Win:
	}
	v := tea.NewView(view)
	v.AltScreen = true
	v.WindowTitle = "GOsnake"
	return v
}
