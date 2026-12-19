// Package apple
package apple

import (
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

func (apple *Apple) NextApple(board *board.Board, snakePos board.Position) {
	pos := board.GetRandomPos()
	for ; pos == snakePos; pos = board.GetRandomPos() {
	}
	apple.Pos = pos
}
