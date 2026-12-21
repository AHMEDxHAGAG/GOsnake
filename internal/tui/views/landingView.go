// Package views
package views

import (
	"charm.land/lipgloss/v2"
	"charm.land/lipgloss/v2/list"
	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
	"github.com/common-nighthawk/go-figure"
)

func LandingView(Board *board.Board, Curr utility.Mode) string {
	return landingBoardComponent(Board, Curr)
}

func landingBoardComponent(
	Board *board.Board,
	Curr utility.Mode,
) string {
	border := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(tone.Charple).
		BorderTop(true).BorderBottom(true).BorderRight(true).BorderLeft(true).
		Width(int(Board.Width)).Height(int(Board.Height))
	landingContent := ""
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(tone.Julep).
		Render(
			figure.NewFigure("GOsnake", "doom", true).String(),
		)
	landingContent += title + "\n" +
		lipgloss.NewStyle().Foreground(tone.Dew).Render("Game Difficulity Can Be Changed By Resizing The Panel, The Smaller Panel Means Higher Difficulity") +
		"\n" +
		lipgloss.NewStyle().Foreground(tone.Sakura).Render("*You Cant Change The Panel Size After The Game Starts*") +
		"\n\n"

	gameOptions := lipgloss.NewStyle().
		AlignHorizontal(lipgloss.Left).
		Render(
			list.New("Default", "Timed").
				Enumerator(func(items list.Items, index int) string {
					space := ""
					if Curr == utility.Mode(index) {
						space = "Pick -> "
					}
					return space
				}).
				EnumeratorStyle(
					lipgloss.NewStyle().
						Bold(true).
						Foreground(tone.Charple),
				).
				String(),
		)
	landingContent += gameOptions
	return border.Render(
		lipgloss.NewStyle().
			Width(int(Board.Width)).Height(Board.Height - 3).
			AlignVertical(lipgloss.Center).AlignHorizontal(lipgloss.Center).
			Render(landingContent))
}
