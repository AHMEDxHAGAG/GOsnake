// Package views
package views

import (
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/common-nighthawk/go-figure"
)

func LandingView(Board *board.Board) string {
	return landingBoardComponent(Board)
}

func landingBoardComponent(
	Board *board.Board,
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
	landingContent += title

	return border.Render(landingContent)
}
