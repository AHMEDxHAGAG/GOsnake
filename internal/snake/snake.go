// Package snake
package snake

import (
	"slices"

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
	Body
	Direction
}

func NewSnake(pos board.Position) Snake {
	return Snake{
		Body: Body{
			pos,
		},
		Direction: Up,
	}
}

func (s Snake) ChangeSnakePos(newDir Direction) Snake {
	s.Direction = newDir
	return s
}

func (s Snake) UpdateSnakeBody(apple bool) Snake {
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
	if !apple {
		s.Body = s.Body[:len(s.Body)-2]
	}
	return s
}
