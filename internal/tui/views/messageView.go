// Package views
package views

import (
	"charm.land/lipgloss/v2"
	"charm.land/tone"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/apple"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/board"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/snake"
	"github.com/AHMEDxHAGAG/GOsnake/internal/game/utility"
	"github.com/common-nighthawk/go-figure"
)

func MessageView(
	Snake *snake.Snake,
	Apple *apple.Apple,
	Board *board.Board,
	Mode utility.Mode,
	BigMsg string,
	SmallMsg string,
	BorderColor tone.Key,
	Timer *utility.Timer,
) string {
	return titleComponent(Board, Apple, Mode, Timer) + messageBoardComponent(Board, BigMsg, SmallMsg, BorderColor)
}

func messageBoardComponent(
	Board *board.Board,
	BigMsg string,
	SmallMsg string,
	BorderColor tone.Key,
) string {
	border := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(BorderColor).
		BorderTop(true).BorderBottom(true).BorderRight(true).BorderLeft(true).
		Width(int(Board.Width)).Height(int(Board.Height - 1))
	content := ""
	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(tone.Julep).
		Render(
			figure.NewFigure(BigMsg, "doom", true).String(),
		)
	content += title + "\n" +
		lipgloss.NewStyle().Foreground(tone.Dew).Render(SmallMsg)

	return border.Render(
		lipgloss.NewStyle().
			Width(int(Board.Width)).Height(Board.Height/2 + 1).
			AlignVertical(lipgloss.Center).AlignHorizontal(lipgloss.Center).
			Render(content))
}
