// Package apple
package apple

import (
	"slices"

	"github.com/AHMEDxHAGAG/GOsnake/internal/board"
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

func (apple *Apple) NextApple(board *board.Board, snakeBody []board.Position) {
	pos := board.GetRandomPos()
	for {
		pos = board.GetRandomPos()
		good := !slices.Contains(snakeBody, pos)
		if good {
			apple.Pos = pos
			return
		}
	}
}
