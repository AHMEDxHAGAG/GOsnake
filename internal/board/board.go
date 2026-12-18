// Package board
package board

import (
	"math/rand"
)

type Position struct {
	X int
	Y int
}

type Board struct {
	width  int
	height int
}

// TODO : need to find a way how to get the dimensions of the board (terminal)
func New() Board {
	return Board{}
}

func (b Board) GetCenterPos() Position {
	return Position{
		b.width / 2, b.height / 2,
	}
}

func (b Board) GetRandomPos() Position {
	return Position{
		rand.Intn(b.width),
		rand.Intn(b.height),
	}
}
