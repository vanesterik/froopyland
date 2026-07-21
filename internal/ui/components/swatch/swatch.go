package swatch

import (
	"charm.land/lipgloss/v2"
	"github.com/vanesterik/froopyland/internal/utils"
)

type Swatch struct {
	Color    string
	Selected bool
	Width    int
}

func (swatch Swatch) View() string {
	isDark, _ := utils.IsDarkColor(swatch.Color)
	foreground := "#FFFFFF"
	if !isDark {
		foreground = "#000000"
	}

	prefix := "    "
	suffix := ""
	if swatch.Selected {
		prefix = ">>> "
		suffix = " <<<"
	}

	style := lipgloss.
		NewStyle().
		Background(lipgloss.Color(swatch.Color)).
		Foreground(lipgloss.Color(foreground)).
		Padding(1, 2).
		Width(swatch.Width).
		Render(prefix + swatch.Color + suffix)

	return style
}
