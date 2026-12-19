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

/*
what i need:
- snake -> it could be a slice of custom struct of type of their movement and their x and y pos
- apple -> x, y  pos, and the snake get bigger when its 0 ind pos is the same pos of the apple
- boundries -> hard-coded and hard-rendered and defaults and when its touched the game ends
- the board -> i will make it have fixed length and width for now, idk how it will be dynamic

	i think that i will need time.tick
		for the actual movemnt and key pressed for changing the direction of movement
*/

type model struct {
	*snake.Snake
	*apple.Apple
	*board.Board
}

func newModel(board *board.Board) model {
	return model{
		Board: board,
		Snake: snake.New(board),
		Apple: apple.New(board),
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
	var board strings.Builder
	for i := 0; i < m.Height; i++ {
		var line strings.Builder
		for j := 0; j < m.Width; j++ {
			if i == 0 || j == 0 || i == (m.Height-2) || j == (m.Width-1) {
				line.WriteString("=")
				continue
			}
			line.WriteString(" ")
		}
		board.WriteString(line.String())
		board.WriteString("\n")
	}
	game += board.String() + "\n"
	game += "press q or ctrl+c to quit"
	v := tea.NewView(game)
	v.AltScreen = true
	v.WindowTitle = "GOsnake"
	return v
}

func main() {
	program := tea.NewProgram(newModel(board.New()))
	if _, err := program.Run(); err != nil {
		fmt.Printf("\nProblem Happened: %s", err)
		os.Exit(1)
	}
}
