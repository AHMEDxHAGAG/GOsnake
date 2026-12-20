// Package tui
package tui

import (
	"charm.land/bubbles/v2/stopwatch"
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// switch m.Page {
	// case Game:
	// 	return snakeUpdate(m, msg)
	// }
	// return m, nil

	return snakeUpdate(m, msg)
}

func snakeUpdate(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Board.SetBoardDimensions(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "w", "up":
			m.Snake.ChangePos(snake.Up)
		case "a", "left":
			m.Snake.ChangePos(snake.Left)
		case "s", "down":
			m.Snake.ChangePos(snake.Down)
		case "d", "right":
			m.Snake.ChangePos(snake.Right)
		case "space", "p":
			switch m.Page {
			case views.Game:
				m.Page = views.Pause
			case views.Pause:
				m.Page = views.Game
			}
			return m, m.Stopwatch.Toggle()
		}
	case stopwatch.TickMsg:
		curr := board.Position{
			X: m.Snake.Body[0].X, Y: m.Snake.Body[0].Y,
		}
		if xBoundry, yBoundry := board.CheckBoundries(curr, m.Board.Height, m.Board.Width); xBoundry || yBoundry {
			return m, tea.Quit
		}
		if m.Snake.CheckHitBody(curr) {
			return m, tea.Quit
		}
		m.Snake.UpdateBody(m.Board, m.Apple)
	}
	var cmd tea.Cmd
	m.Stopwatch, cmd = m.Stopwatch.Update(msg)
	return m, cmd
}
