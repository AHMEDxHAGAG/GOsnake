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
		Width:  20,
		Height: 20,
	}
}

func (b *Board) GetCenterPos() Position {
	return Position{
		b.Width / 2, b.Height / 2,
	}
}

func (b *Board) GetRandomPos() Position {
	return Position{
		rand.Intn(b.Width),
		rand.Intn(b.Height),
	}
}

func (b *Board) SetBoardDimensions(dimensions tea.WindowSizeMsg) {
	b.Height = dimensions.Height
	b.Width = dimensions.Width
}
