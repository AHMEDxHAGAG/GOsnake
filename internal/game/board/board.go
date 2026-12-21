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
	Width     int
	Height    int
	OrgWidth  int
	OrgHeight int
}

func New() *Board {
	return &Board{
		Width:  20,
		Height: 20,
	}
}

func (b *Board) GetCenterPos() Position {
	return Position{
		CalcRightBoundry(b.Width) / 2, CalcRightBoundry(b.Height) / 2,
	}
}

func (b *Board) GetRandomPos() Position {
	x := 0
	if b.Width%2 == 0 {
		x = (rand.Intn(b.Width/2-2) + 1)
	} else {
		x = (rand.Intn(b.Width/2-1) + 1)
	}
	y := rand.Intn(b.Height-3) + 1
	pos := Position{x, y}
	return pos
}

func (b *Board) SetBoardDimensions(dimensions tea.WindowSizeMsg) {
	b.Height = dimensions.Height
	b.Width = dimensions.Width
}

func (b *Board) SetOrgBoardDimensions(Height, Width int) {
	b.OrgHeight = Height
	b.OrgWidth = Width
}

func CheckBoundries(pos Position, maxH, maxW int) (xBoundry bool, yBoundry bool) {
	if maxW%2 == 0 {
		return pos.X == (maxW/2)-1 || pos.X == 0, pos.Y == (maxH-2) || pos.Y == 0
	} else {
		return pos.X == (maxW/2) || pos.X == 0, pos.Y == (maxH-2) || pos.Y == 0
	}
}

func CalcRightBoundry(maxW int) int {
	if maxW%2 == 0 {
		return (maxW / 2) - 1
	} else {
		return (maxW / 2)
	}
}

func CheckPanelSize(nowH, nowW, orgH, orgW int) bool {
	return nowH == orgH && nowW == orgW
}
