// Package apple
package apple

import (
	"slices"

	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
)

type Apple struct {
	Count    int
	MaxScore int
	Pos      board.Position
	Color    tone.Key
}

func New(gameBoard *board.Board, tracker *utility.ColorTrack) *Apple {
	maxScore := utility.GetMaxScore()
	apple := &Apple{Count: 0, MaxScore: maxScore}
	apple.NextApple(gameBoard, []board.Position{
		{X: 5, Y: 1},
		{X: 4, Y: 1},
	},
		tracker,
	)
	return apple
}

func (apple *Apple) NextApple(boardGame *board.Board, snakeBody []board.Position, tracker *utility.ColorTrack) {
	apple.Color = tracker.GetNextColor()
	for {
		pos := boardGame.GetRandomPos()
		good := !slices.Contains(snakeBody, pos)
		if good {
			apple.Pos = pos
			return
		}
	}
}
