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
	x := 0
	if b.Width%2 == 0 {
		x = ((rand.Intn(b.Width-1) + 1) / 2)
	} else {
		x = ((rand.Intn(b.Width-1) + 1) / 2) + 1
	}
	y := rand.Intn(b.Height-1) + 1
	pos := Position{x, y}
	return pos
}

func (b *Board) SetBoardDimensions(dimensions tea.WindowSizeMsg) {
	b.Height = dimensions.Height
	b.Width = dimensions.Width
}

func CheckBoundries(pos Position, maxH, maxW int) bool {
	if maxW%2 == 0 {
		return pos.Y == 0 || pos.X == 0 || pos.Y == (maxH-2) || pos.X == (maxW/2)-1
	} else {
		return pos.Y == 0 || pos.X == 0 || pos.Y == (maxH-2) || pos.X == (maxW/2)
	}
}
