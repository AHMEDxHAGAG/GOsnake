package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func landingUpdate(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Board.SetBoardDimensions(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "w", "up":
			m.Mode = utility.Default
		case "s", "down":
			m.Mode = utility.Timed
		case "enter":
			m.Board.SetOrgBoardDimensions(m.Board.Height, m.Board.Width)
			m.Page = views.Game
		}
	}
	var cmd tea.Cmd
	m.Stopwatch, cmd = m.Stopwatch.Update(msg)
	return m, cmd
}
