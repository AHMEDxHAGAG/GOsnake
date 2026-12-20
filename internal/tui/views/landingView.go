// Package views
package views

import (
	"charm.land/lipgloss/v2"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
)

func LandingView(Board *board.Board) string {
	return landingBoardComponent(Board)
}

func landingBoardComponent(
	Board *board.Board,
) string {
	border := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("63")).
		BorderTop(true).BorderBottom(true).BorderRight(true).BorderLeft(true).
		Width(int(Board.Width)).Height(int(Board.Height)).
		Align(lipgloss.Center).AlignVertical(lipgloss.Center)
	landingContent := ""
	title := lipgloss.NewStyle().
		Render("Snake Game")
	landingContent += title
	return border.Render(landingContent)
}
