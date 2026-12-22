// Package tui
package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func (m Model) View() tea.View {
	var view string
	switch m.Page {
	case views.Landing:
		view = views.LandingView(m.Board, m.Mode)
	case views.Game:
		view = views.GameView(m.Snake, m.Apple, m.Board, m.Mode, m.Timer)
	case views.Pause:
		view = views.MessageView(m.Snake, m.Apple, m.Board, m.Mode, "Paused", "*Press p/space to resume the game*", tone.Charple, m.Timer)
	case views.Unplayable:
		view = views.MessageView(m.Snake, m.Apple, m.Board, m.Mode, "Wrong Panel Size", "*Cant Change The Panel Size While Playing*", tone.Pom, m.Timer)
	case views.End:
		view = views.MessageView(m.Snake, m.Apple, m.Board, m.Mode, "Game Over", "*Press q to quit, r to restart*", tone.Pom, m.Timer)
	}
	v := tea.NewView(view)
	v.AltScreen = true
	v.WindowTitle = "GOsnake"
	return v
}
