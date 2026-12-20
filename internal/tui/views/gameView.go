// Package views
package views

import (
	"fmt"
	"strings"

	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
)

func GameView(Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
) string {
	game := ""
	gameName := "GOsnake"
	commands := "wasd/↑←↓→ for controls, q/ctrl+c for quit, p/space for pause"
	score := fmt.Sprintf("Score: %d", Apple.Count)
	total := Board.Width - (len(gameName) + len(commands) + len(score))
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
	for y := 0; y < Board.Height; y++ {
		var line strings.Builder
		for x := 0; x < (Board.Width/2)+1; x++ {
			curr := board.Position{X: x, Y: y}
			if ok, pos := Snake.CheckPosBody(curr); ok {
				if board.CheckBoundries(curr, Board.Height, Board.Width) {
					line.WriteString("X")
				} else if pos != 0 {
					line.WriteString("■")
				} else {
					line.WriteString("⬤")
				}
			} else if Apple.Pos == curr {
				line.WriteString("0")
			} else if board.CheckBoundries(curr, Board.Height, Board.Width) {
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
	return game
}
