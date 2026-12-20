// Package views
package views

import (
	"strings"

	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
)

func GameView(Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
) string {
	return titleComponent(Board, Apple) + snakeBoardComponent(Snake, Apple, Board)
}

func snakeBoardComponent(Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
) string {
	var boardGame strings.Builder
	for y := 0; y < Board.Height; y++ {
		var line strings.Builder
		for x := 0; x < (Board.Width/2)+1; x++ {
			curr := board.Position{X: x, Y: y}
			if ok, pos := Snake.CheckPosBody(curr); ok {
				if xboundry, yboundry := board.CheckBoundries(curr, Board.Height, Board.Width); xboundry || yboundry {
					line.WriteString(snakeDeathShape)
				} else if pos != 0 {
					line.WriteString(snakeBodyShape)
				} else {
					line.WriteString(snakeHeadShape)
				}
			} else if Apple.Pos == curr {
				line.WriteString(appleShape)
			} else if xBoundry, yBoundry := board.CheckBoundries(curr, Board.Height, Board.Width); xBoundry || yBoundry {
				if xBoundry && (y != 0 && y != Board.Height-2) {
					if x == (Board.Width/2)-1 {
						line.WriteString(emptyShape + vBorderShape)
					} else {
						line.WriteString(vBorderShape + emptyShape)
					}
				} else if yBoundry {
					line.WriteString(hBorderShape)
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
