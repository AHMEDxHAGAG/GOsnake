// Package tui
package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
)

func (m model) View() tea.View {
	game := ""
	gameName := "GOsnake"
	commands := "wasd/↑←↓→ for controls, q/ctrl+c for quit, p/space for pause"
	score := fmt.Sprintf("Score: %d", m.Apple.Count)
	total := m.Board.Width - (len(gameName) + len(commands) + len(score))
	var title strings.Builder
	title.WriteString(gameName)
	for j := 0; j < total/2; j++ {
		title.WriteString(" ")
	}
	title.WriteString(commands)
	for j := 0; j < total/2; j++ {
		title.WriteString(" ")
	}

	title.WriteString(score)
	game += title.String() + "\n"
	var boardGame strings.Builder
	for y := 0; y < m.Board.Height; y++ {
		var line strings.Builder
		for x := 0; x < (m.Board.Width/2)+1; x++ {
			curr := board.Position{X: x, Y: y}
			if m.Snake.CheckPosBody(curr) {
				if board.CheckBoundries(curr, m.Board.Height, m.Board.Width) {
					line.WriteString("X")
				} else {
					line.WriteString("■")
				}
			} else if m.Apple.Pos == curr {
				line.WriteString("0")
			} else if board.CheckBoundries(curr, m.Board.Height, m.Board.Width) {
				line.WriteString("=")
			} else {
				line.WriteString(" ")
			}
			line.WriteString(" ")

		}
		boardGame.WriteString(line.String())
		boardGame.WriteString("\n")
	}
	game += boardGame.String() + "\n"
	game += "press q or ctrl+c to quit"
	v := tea.NewView(game)
	v.AltScreen = true
	v.WindowTitle = "GOsnake"
	return v
}
