// Package snake
package snake

import (
	"slices"

	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/mode"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/speed"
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

func New() *Snake {
	pos1 := board.Position{
		X: 5,
		Y: 1,
	}
	pos2 := board.Position{
		X: pos1.X - 1,
		Y: pos1.Y,
	}
	return &Snake{
		Body: Body{
			pos1,
			pos2,
		},
		Direction: Right,
	}
}

func (s *Snake) ChangePos(newDir Direction) {
	if len(s.Body) > 1 {
		var preHeadDir Direction
		switch {
		case s.Body[0].X-s.Body[1].X == -1:
			preHeadDir = Right
		case s.Body[0].X-s.Body[1].X == 1:
			preHeadDir = Left
		case s.Body[0].Y-s.Body[1].Y == 1:
			preHeadDir = Up
		case s.Body[0].Y-s.Body[1].Y == -1:
			preHeadDir = Down
		}
		if preHeadDir == newDir {
			return
		}
	}
	s.Direction = newDir
}

func (s *Snake) UpdateBody(board *board.Board, apple *apple.Apple, sp speed.Speed, m mode.Mode) speed.Speed {
	newPos := s.Body[0]
	switch s.Direction {
	case Up:
		newPos.Y--
	case Down:
		newPos.Y++
	case Right:
		newPos.X++
	case Left:
		newPos.X--
	}
	s.Body = slices.Insert(s.Body, 0, newPos)
	if apple.Pos == s.Body[0] {
		apple.Count++
		apple.NextApple(board, s.Body)
		if m == mode.Default {
			return speed.SpeedUp(sp)
		}
	} else {
		s.Body = s.Body[:len(s.Body)-1]
	}
	return sp
}

func (s *Snake) CheckPosBody(pos board.Position) bool {
	return slices.Contains(s.Body, pos)
}

func (s *Snake) CheckHitBody(pos board.Position) bool {
	for i := range s.Body {
		if (pos == s.Body[i]) && (i != 0) {
			return true
		}
	}
	return false
}
