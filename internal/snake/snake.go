// Package snake
package snake

type Direction int

const ( // inspired by WASD
	Up Direction = iota
	Left
	Down
	Right
)

type Position struct {
	X int
	Y int
}

type Body []Position

type Snake struct {
	Body
	Direction
}

func NewSnake() Snake {
	return Snake{
		Body: Body{
			Position{
				0, // placeholder
				0, // placeholder
			},
		},
		Direction: Up,
	}
}

func (s Snake) ChangeSnakePos(newDir Direction) Snake {
	// s[0].MoveDir = newDir
	return s.UpdateSnakeBody()
}

func (s Snake) UpdateSnakeBody() Snake {
	// for i := range s {
	// 	if i == 0 {
	// 		continue
	// 	}
	// }
	return s
}
