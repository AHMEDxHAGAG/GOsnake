// Package board
package board

import (
	"math/rand"

	tea "charm.land/bubbletea/v2"
)

type Position struct {
	X int
	Y int
}

type Board struct {
	Width  int
	Height int
}

// TODO : need to find a way how to get the dimensions of the board (terminal)
func New() *Board {
	return &Board{
		Width:  3,
		Height: 3,
	}
}

func (b *Board) GetCenterPos() Position {
	return Position{
		b.Width / 2, b.Height / 2,
	}
}

func (b *Board) GetRandomPos() Position {
	x := rand.Intn(b.Width-1) + 1
	y := rand.Intn(b.Height-1) + 1
	pos := Position{x, y}
	return pos
}

func (b *Board) SetBoardDimensions(dimensions tea.WindowSizeMsg) {
	b.Height = dimensions.Height
	b.Width = dimensions.Width
}

func CheckBoundries(x, y, maxH, maxW int) bool {
	return y == 0 || x == 0 || y == (maxH-2) || x == (maxW-1)
}
