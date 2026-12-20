// Package tui
package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch m.Page {
	case views.Game:
		return snakeUpdate(m, msg)
	case views.Landing:
		return landingUpdate(m, msg)
	case views.Win:
		return endGameUpdate(m, msg)
	case views.Lose:
		return endGameUpdate(m, msg)
	case views.Unplayable:
		return unPlayableUpdate(m, msg)
	case views.Pause:
		return pauseUpdate(m, msg)
	default:
		return m, nil
	}
}
