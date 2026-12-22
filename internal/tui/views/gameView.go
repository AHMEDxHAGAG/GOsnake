// Package views
package views

import (
	"strings"

	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
)

func GameView(
	Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
	Mode utility.Mode,
	Timer *utility.Timer,
) string {
	return titleComponent(Board, Apple, Mode, Timer) + snakeBoardComponent(Snake, Apple, Board)
}

func snakeBoardComponent(
	Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
) string {
	border := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForegroundBlend(
			tone.Cherry,
			tone.Charple,
			tone.Guac,
			tone.Charple,
			tone.Sriracha,
		).
		BorderTop(true).BorderBottom(true).BorderRight(true).BorderLeft(true).
		Width(int(Board.Width)).Height(int(Board.Height - 1))
	var boardGame strings.Builder
	for y := 1; y < Board.Height-2; y++ {
		var line strings.Builder
		for x := 1; x < (Board.Width / 2); x++ {
			curr := board.Position{X: x, Y: y}
			if ok, val := Snake.CheckPosBody(curr); ok {
				line.WriteString(lipgloss.NewStyle().Foreground(Snake.BodyColor[val]).Render(snakeShape))
			} else if Apple.Pos == curr {
				line.WriteString(lipgloss.NewStyle().Foreground(Apple.Color).Render(appleShape))
			} else {
				line.WriteString(emptyShape + emptyShape)
			}
		}
		boardGame.WriteString(line.String())
		if y != Board.Height-3 {
			boardGame.WriteString("\n")
		}
	}
	board := lipgloss.NewStyle().SetString(boardGame.String())
	return border.Render(board.String())
}
