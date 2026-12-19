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

func New(board *board.Board) *Apple {
	return &Apple{
		0,
		board.GetRandomPos(),
	}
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
