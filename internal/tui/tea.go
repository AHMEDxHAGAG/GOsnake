// Package tui
package tui

import (
	"fmt"
	"os"

	"charm.land/bubbles/v2/stopwatch"
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
	"github.com/AHMEDxHAGAG/GOsnake/internal/tui/views"
)

type Model struct {
	Snake        *snake.Snake
	Apple        *apple.Apple
	Board        *board.Board
	Mode         utility.Mode
	Stopwatch    stopwatch.Model
	Page         views.Page
	Speed        utility.Speed
	Timer        *utility.Timer
	ColorTracker *utility.ColorTrack
}

func newModel(
	board *board.Board,
	snake *snake.Snake,
	apple *apple.Apple,
	mode utility.Mode,
	stopwatch stopwatch.Model,
	page views.Page,
	speed utility.Speed,
	timer *utility.Timer,
	colorTracker *utility.ColorTrack,
) Model {
	return Model{
		Board:        board,
		Snake:        snake,
		Apple:        apple,
		Mode:         mode,
		Stopwatch:    stopwatch,
		Page:         page,
		Speed:        speed,
		Timer:        timer,
		ColorTracker: colorTracker,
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
	Snake := snake.New()
	Tracker := utility.NewColorTracker()
	Apple := apple.New(Board, Tracker)
	Speed := utility.NewSpeed()
	Timer := utility.NewTimer()
	Stopwatch := stopwatch.New(stopwatch.WithInterval(Speed))
	Page := views.Landing

	return newModel(
		Board,
		Snake,
		Apple,
		utility.Default,
		Stopwatch,
		Page,
		Speed,
		Timer,
		Tracker,
	)
}
