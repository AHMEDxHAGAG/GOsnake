// Package apple
package apple

import (
	"slices"

	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
)

type Apple struct {
	Count int
	Pos   board.Position
}

func New(gameBoard *board.Board) *Apple {
	apple := &Apple{Count: 0}
	apple.NextApple(gameBoard, []board.Position{
		{X: 1, Y: 1},
	})
	return apple
}

func (apple *Apple) NextApple(boardGame *board.Board, snakeBody []board.Position) {
	for {
		pos := boardGame.GetRandomPos()
		good := !slices.Contains(snakeBody, pos)
		if good {
			apple.Pos = pos
			return
		}
	}
}
