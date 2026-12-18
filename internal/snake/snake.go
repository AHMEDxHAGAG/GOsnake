// Package snake
package snake

import (
	"slices"

	"github.com/AHMEDxHAGAG/GOsnake/internal/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/board"
)

type Direction int

const ( // inspired by WASD
	Up Direction = iota
	Left
	Down
	Right
)

type Body []board.Position

type Snake struct {
	Direction
	Body
}

func New(board *board.Board) *Snake {
	return &Snake{
		Body: Body{
			board.GetCenterPos(),
		},
		Direction: Up,
	}
}

func (s *Snake) ChangePos(newDir Direction) {
	s.Direction = newDir
}

func (s *Snake) UpdateBody(apple *apple.Apple) {
	newPos := s.Body[0]
	switch s.Direction {
	case Up:
		newPos.Y++
	case Down:
		newPos.Y--
	case Right:
		newPos.X++
	case Left:
		newPos.X--
	}
	s.Body = slices.Insert(s.Body, 0, newPos)
	if (apple.Pos.X == s.Body[0].X) && (apple.Pos.Y == s.Body[0].Y) {
		apple.Count++
	} else {
		s.Body = s.Body[:len(s.Body)-1]
	}
}
