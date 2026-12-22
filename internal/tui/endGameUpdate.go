package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func endGameUpdate(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Board.SetBoardDimensions(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "r":
			m.Snake = snake.New()
			m.ColorTracker = utility.NewColorTracker()
			m.Apple = apple.New(m.Board, m.ColorTracker)
			m.Page = views.Landing
			m.Mode = utility.Default
			m.Speed = utility.NewSpeed()
			m.Timer = utility.NewTimer()
		}
	}
	var cmd tea.Cmd
	m.Stopwatch, cmd = m.Stopwatch.Update(msg)
	return m, cmd
}
