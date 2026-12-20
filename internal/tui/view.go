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
	Unplayable
	Lose
	Win
)

func (m Model) View() tea.View {
	var view string
	switch m.Page {
	case Landing:
		view = views.LandingView(m.Board, m.Mode)
	case Game:
		view = views.GameView(m.Snake, m.Apple, m.Board)
	case Pause:
		view = views.MessageView(m.Snake, m.Apple, m.Board, "Paused")
	case Unplayable:
		view = views.MessageView(m.Snake, m.Apple, m.Board, "Restore The Original Panel Size; Cant Chaneg The Panel Size While Playing")
	case Lose:
	case Win:
	}
	v := tea.NewView(view)
	v.AltScreen = true
	v.WindowTitle = "GOsnake"
	return v
}
