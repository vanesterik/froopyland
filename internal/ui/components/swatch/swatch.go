package swatch

import "charm.land/lipgloss/v2"

func New(color string, width int) string {
	s := lipgloss.
		NewStyle().
		Margin(0, 1, 0, 0).
		Padding(2, 1).
		Background(lipgloss.Color(color)).
		Foreground(lipgloss.Color("#000000")).
		Width(width).
		Render(color)

	return s
}
