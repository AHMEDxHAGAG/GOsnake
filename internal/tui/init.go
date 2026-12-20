// Package tui
package tui

import tea "charm.land/bubbletea/v2"

func (m Model) Init() tea.Cmd {
	return m.Stopwatch.Init()
}
