package main

import (
	"fmt"
	"os"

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
	snake.Snake
	apple.Apple
}

func newModel() model {
	return model{
		Snake: snake.NewSnake(
			board.Position{
				X: 0,
				Y: 0,
			}),
		Apple: 0,
	}
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	game := fmt.Sprintf("Snake Game            %d\n", m.apples)
	return tea.NewView(game)
}

func main() {
	program := tea.NewProgram(newModel())
	if _, err := program.Run(); err != nil {
		fmt.Printf("\nProblem Happened: %s", err)
		os.Exit(1)
	}
}
