// Package tui
package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

type Page int

const (
	Landing Page = iota
	Game
	Pause
	End
)

func (m Model) View() tea.View {
	var view string
	switch m.Page {
	case Landing:
	case Game:
		view = views.GameView(m.Snake, m.Apple, m.Board)
	case Pause:
		view = views.PauseView(m.Snake, m.Apple, m.Board)
	case End:
	}
	v := tea.NewView(view)
	v.AltScreen = true
	v.WindowTitle = "GOsnake"
	return v
}
