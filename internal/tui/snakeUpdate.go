// Package tui
package tui

import (
	"time"

	"charm.land/bubbles/v2/stopwatch"
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

func snakeUpdate(m Model, msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Board.SetBoardDimensions(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			utility.UpdateMaxScore(m.Apple.MaxScore)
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
			m.Page = views.Pause
			return m, m.Stopwatch.Toggle()
		}
	case stopwatch.TickMsg:
		curr := board.Position{
			X: m.Snake.Body[0].X, Y: m.Snake.Body[0].Y,
		}
		if xBoundry, yBoundry := board.CheckBoundries(curr, m.Board.Height, m.Board.Width); xBoundry || yBoundry || m.Snake.CheckHitBody(curr) {
			utility.UpdateMaxScore(m.Apple.MaxScore)
			m.Page = views.End
		}
		m.Speed = m.Snake.UpdateBody(m.Board, m.Apple, m.Speed, m.Mode, m.ColorTracker)
	}
	if !board.CheckPanelSize(m.Board.Height, m.Board.Width, m.Board.OrgHeight, m.Board.OrgWidth) {
		m.Page = views.Unplayable
	}
	var cmd tea.Cmd
	m.Stopwatch, cmd = m.Stopwatch.Update(msg)
	m.Stopwatch.Interval = m.Speed * time.Millisecond
	return m, cmd
}
