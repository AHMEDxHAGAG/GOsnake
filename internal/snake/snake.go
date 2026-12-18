// Package snake
package snake

type Position struct {
	X int
	Y int
}

type SnakeBody struct {
	Pos     Position
	MoveDir string
}

type Snake []SnakeBody

func NewSnake() Snake {
	return Snake{
		SnakeBody{
			MoveDir: "Left",
			Pos: Position{ // the Position values are placeholder for now
				X: 0,
				Y: 0,
			},
		},
	}
}

func (s *Snake) ChangeSnakePos() {
}
