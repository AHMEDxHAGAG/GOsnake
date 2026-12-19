package main

import (
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/snake"
)

type model struct {
	*snake.Snake
	*apple.Apple
	*board.Board
}

func newModel(board *board.Board, snake *snake.Snake, apple *apple.Apple) model {
	return model{
		Board: board,
		Snake: snake,
		Apple: apple,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.SetBoardDimensions(msg)
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "w":
			m.ChangePos(snake.Up)
		case "a":
			m.ChangePos(snake.Left)
		case "s":
			m.ChangePos(snake.Down)
		case "d":
			m.ChangePos(snake.Right)
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	game := ""
	score := fmt.Sprintf("Score: %d", m.Count)
	var title strings.Builder
	title.WriteString("GOsnake")
	for j := title.Len(); j < (m.Width - len(score)); j++ {
		title.WriteString(" ")
	}
	title.WriteString(score)
	game += title.String() + "\n"
	var boardGame strings.Builder
	for y := 0; y < m.Height; y++ {
		var line strings.Builder
		for x := 0; x < m.Width; x++ {
			curr := board.Position{X: x, Y: y}
			if m.Snake.CheckPosBody(curr) {
				if board.CheckBoundries(m.Body[0].X, m.Body[0].Y, m.Height, m.Width) {
					line.WriteString("X")
				} else {
					line.WriteString("■")
				}
			} else if m.Apple.Pos == curr {
				line.WriteString("0")
			} else if board.CheckBoundries(x, y, m.Height, m.Width) {
				line.WriteString("=")
			} else {
				line.WriteString(" ")
			}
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
	program := tea.NewProgram(newModel(Board, Snake, Apple))
	if _, err := program.Run(); err != nil {
		fmt.Printf("\nProblem Happened: %s", err)
		os.Exit(1)
	}
}
