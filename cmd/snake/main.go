package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/stopwatch"
	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/snake"
)

type model struct {
	*snake.Snake
	*apple.Apple
	*board.Board
	stopwatch stopwatch.Model
}

func newModel(board *board.Board, snake *snake.Snake, apple *apple.Apple, stopwatch stopwatch.Model) model {
	return model{
		Board:     board,
		Snake:     snake,
		Apple:     apple,
		stopwatch: stopwatch,
	}
}

func (m model) Init() tea.Cmd {
	return m.stopwatch.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetBoardDimensions(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "w", "up":
			m.ChangePos(snake.Up)
		case "a", "left":
			m.ChangePos(snake.Left)
		case "s", "down":
			m.ChangePos(snake.Down)
		case "d", "right":
			m.ChangePos(snake.Right)
		case "space", "p":
			return m, m.stopwatch.Toggle()
		}
	case stopwatch.TickMsg:
		curr := board.Position{
			X: m.Body[0].X, Y: m.Body[0].Y,
		}
		if board.CheckBoundries(curr, m.Height, m.Width) {
			return m, tea.Quit
		}
		if m.CheckHitBody(curr) {
			return m, tea.Quit
		}
		m.UpdateBody(m.Board, m.Apple)
	}
	var cmd tea.Cmd
	m.stopwatch, cmd = m.stopwatch.Update(msg)
	return m, cmd
}

func (m model) View() tea.View {
	game := ""
	gameName := "GOsnake"
	commands := "wasd/↑←↓→ for controls, q/ctrl+c for quit, p/space for pause"
	score := fmt.Sprintf("Score: %d", m.Count)
	total := m.Width - (len(gameName) + len(commands) + len(score))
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
	for y := 0; y < m.Height; y++ {
		var line strings.Builder
		for x := 0; x < (m.Width/2)+1; x++ {
			curr := board.Position{X: x, Y: y}
			if m.Snake.CheckPosBody(curr) {
				if board.CheckBoundries(curr, m.Height, m.Width) {
					line.WriteString("X")
				} else {
					line.WriteString("■")
				}
			} else if m.Apple.Pos == curr {
				line.WriteString("0")
			} else if board.CheckBoundries(curr, m.Height, m.Width) {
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
