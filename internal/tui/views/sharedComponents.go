// Package views
package views

import (
	"fmt"
	"strings"

	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
)

type Page int

const (
	Landing Page = iota
	Game
	Pause
	Unplayable
	Lose
	Win
)

const (
	appleShape      = "🍎"
	snakeBodyShape  = "🟩"
	snakeHeadShape  = "🟢"
	snakeDeathShape = "X"
	emptyShape      = " "
	hBorderShape    = "――"
	vBorderShape    = "│ "
)

func titleComponent(Board *board.Board, Apple *apple.Apple) string {
	gameName := "GOsnake"
	commands := "wasd/Arrows to control, q/ctrl+c to quit, p/space to toggle pause"
	score := fmt.Sprintf("Score: %d", Apple.Count)
	total := Board.Width - (len(gameName) + len(commands) + len(score))
	var title strings.Builder
	title.WriteString(gameName)
	for j := 0; j < total/2; j++ {
		title.WriteString(" ")
	}
	title.WriteString(commands)
	for j := 0; j < total/2; j++ {
		title.WriteString(" ")
	}
	title.WriteString(score)
	return title.String() + "\n"
}
