// Package views
package views

import (
	"strings"

	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
)

func PauseView(
	Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
) string {
	return titleComponent(Board, Apple) + pauseBoardComponent(Board)
}

func pauseBoardComponent(
	Board *board.Board,
) string {
	var boardGame strings.Builder
	for y := 0; y < Board.Height; y++ {
		var line strings.Builder
		if y == (Board.Height / 2) {
			for x := 1; x <= (Board.Width/4)-len("Pa"); x++ {
				curr := board.Position{X: x, Y: y}
				if xBoundry, _ := board.CheckBoundries(curr, Board.Height, Board.Width); xBoundry {
					line.WriteString(vBorderShape)
					if Board.Width%2 == 0 {
						line.WriteString(hBorderShape)
					}
				} else {
					line.WriteString(hBorderShape)
				}
			}
			line.WriteString("Paused")
			for x := Board.Width / 4; x < Board.Width/2-1; x++ {
				curr := board.Position{X: x, Y: y}
				if xBoundry, _ := board.CheckBoundries(curr, Board.Height, Board.Width); xBoundry {
					line.WriteString(vBorderShape)
					if Board.Width%2 == 0 {
						line.WriteString(hBorderShape)
					}
				} else {
					line.WriteString(hBorderShape)
				}
			}
			boardGame.WriteString(line.String())
			boardGame.WriteString("\n")

			continue
		}
		for x := 0; x < (Board.Width/2)+1; x++ {
			curr := board.Position{X: x, Y: y}
			if xBoundry, yBoundry := board.CheckBoundries(curr, Board.Height, Board.Width); xBoundry || yBoundry {
				if yBoundry {
					line.WriteString(hBorderShape)
				} else {
					line.WriteString(vBorderShape)
					if Board.Width%2 == 0 {
						line.WriteString(emptyShape)
					}
				}
			} else {
				line.WriteString(emptyShape + emptyShape)
			}
		}
		boardGame.WriteString(line.String())
		boardGame.WriteString("\n")
	}
	return boardGame.String()
}
