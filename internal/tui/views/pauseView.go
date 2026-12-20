// Package views
package views

import (
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
)

func PauseView(Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
) string {
	return titleComponent(Board, Apple) + messagesBoardComponent(Snake, Apple, Board)
}

func messagesBoardComponent(Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
) string {
	return ""
}
