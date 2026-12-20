// Package views
package views

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/list"
	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/mode"
	"github.com/common-nighthawk/go-figure"
)

func LandingView(Board *board.Board, Curr mode.Mode) string {
	return landingBoardComponent(Board, Curr)
}

func landingBoardComponent(
	Board *board.Board,
	Curr mode.Mode,
) string {
	border := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(tone.Charple).
		BorderTop(true).BorderBottom(true).BorderRight(true).BorderLeft(true).
		Width(int(Board.Width)).Height(int(Board.Height)).
		Align(lipgloss.Center).AlignVertical(lipgloss.Center)
	landingContent := ""
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(tone.Julep).
		Render(
			figure.NewFigure("Snake Game", "doom", true).String(),
		)
	landingContent += title + "\n"
	gameOptions := list.New("Default", "Timed").
		Enumerator(list.Asterisk).
		EnumeratorStyle(lipgloss.NewStyle().Foreground(tone.Charple)).
		String()
	landingContent += gameOptions
	return border.Render(landingContent)
}
