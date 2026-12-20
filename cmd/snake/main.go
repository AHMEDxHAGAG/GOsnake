package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/stopwatch"
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
)

type model struct {
	Snake     *snake.Snake
	Apple     *apple.Apple
	Board     *board.Board
	Stopwatch stopwatch.Model
}

func newModel(board *board.Board, snake *snake.Snake, apple *apple.Apple, stopwatch stopwatch.Model) model {
	return model{
		Board:     board,
		Snake:     snake,
		Apple:     apple,
		Stopwatch: stopwatch,
	}
}

func (m model) Init() tea.Cmd {
	return m.Stopwatch.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Board.SetBoardDimensions(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "w", "up":
			m.Snake.ChangePos(snake.Up)
		case "a", "left":
			m.Snake.ChangePos(snake.Left)
		case "s", "down":
			m.Snake.ChangePos(snake.Down)
		case "d", "right":
			m.Snake.ChangePos(snake.Right)
		case "space", "p":
			return m, m.Stopwatch.Toggle()
		}
	case stopwatch.TickMsg:
		curr := board.Position{
			X: m.Snake.Body[0].X, Y: m.Snake.Body[0].Y,
		}
		if board.CheckBoundries(curr, m.Board.Height, m.Board.Width) {
			return m, tea.Quit
		}
		if m.Snake.CheckHitBody(curr) {
			return m, tea.Quit
		}
		m.Snake.UpdateBody(m.Board, m.Apple)
	}
	var cmd tea.Cmd
	m.Stopwatch, cmd = m.Stopwatch.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	game := ""
	gameName := "GOsnake"
	commands := "wasd/↑←↓→ for controls, q/ctrl+c for quit, p/space for pause"
	score := fmt.Sprintf("Score: %d", m.Apple.Count)
	total := m.Board.Width - (len(gameName) + len(commands) + len(score))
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
	game += title.String() + "\n"
	var boardGame strings.Builder
	for y := 0; y < m.Board.Height; y++ {
		var line strings.Builder
		for x := 0; x < (m.Board.Width/2)+1; x++ {
			curr := board.Position{X: x, Y: y}
			if m.Snake.CheckPosBody(curr) {
				if board.CheckBoundries(curr, m.Board.Height, m.Board.Width) {
					line.WriteString("X")
				} else {
					line.WriteString("■")
				}
			} else if m.Apple.Pos == curr {
				line.WriteString("0")
			} else if board.CheckBoundries(curr, m.Board.Height, m.Board.Width) {
				line.WriteString("=")
			} else {
				line.WriteString(" ")
			}
			line.WriteString(" ")

		}
		boardGame.WriteString(line.String())
		boardGame.WriteString("\n")
	}
	game += boardGame.String() + "\n"
	game += "press q or ctrl+c to quit"
	v := tea.NewView(game)
	v.AltScreen = true
	v.WindowTitle = "GOsnake"
	return v
}

func main() {
	Board := board.New()
	Snake := snake.New(Board)
	Apple := apple.New(Board)
	Stopwatch := stopwatch.New(stopwatch.WithInterval(time.Millisecond * 100))
	program := tea.NewProgram(newModel(Board, Snake, Apple, Stopwatch))
	if _, err := program.Run(); err != nil {
		fmt.Printf("\nProblem Happened: %s", err)
		os.Exit(1)
	}
}
