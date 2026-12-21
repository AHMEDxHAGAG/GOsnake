// Package tui
package tui

import (
	"fmt"
	"os"
	"time"

	"charm.land/bubbles/v2/stopwatch"
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/mode"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/speed"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

type Model struct {
	Snake     *snake.Snake
	Apple     *apple.Apple
	Board     *board.Board
	Mode      mode.Mode
	Stopwatch stopwatch.Model
	Page      views.Page
	Speed     speed.Speed
}

func newModel(board *board.Board, snake *snake.Snake, apple *apple.Apple, mode mode.Mode, stopwatch stopwatch.Model, page views.Page, speed speed.Speed) Model {
	return Model{
		Board:     board,
		Snake:     snake,
		Apple:     apple,
		Mode:      mode,
		Stopwatch: stopwatch,
		Page:      page,
		Speed:     speed,
	}
}

func StartTui() {
	program := tea.NewProgram(DefaultModel())
	if _, err := program.Run(); err != nil {
		fmt.Printf("\nProblem Happened: %s", err)
		os.Exit(1)
	}
}

func DefaultModel() Model {
	Board := board.New()
	Snake := snake.New(Board)
	Apple := apple.New(Board)
	Speed := speed.New()
	Stopwatch := stopwatch.New(stopwatch.WithInterval(time.Millisecond * Speed))
	Page := views.Landing

	return newModel(Board, Snake, Apple, mode.Default, Stopwatch, Page, Speed)
}
