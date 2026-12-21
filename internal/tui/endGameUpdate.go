package tui

import (
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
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
			m.Snake = snake.New(m.Board)
			m.Snake.UpdateBody(m.Board, m.Apple)
			m.Apple.Count = 0
			m.Apple.NextApple(m.Board, m.Snake.Body)
			m.Page = views.Game
		}
	}
	var cmd tea.Cmd
	m.Stopwatch, cmd = m.Stopwatch.Update(msg)
	return m, cmd
}
