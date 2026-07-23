package header

import (
	"fmt"

	"charm.land/lipgloss/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/mode"
)

type Header struct {
	Color   string
	Input   string
	Degrees float64
	Mode    mode.ColorMode
}

func (model Header) View() string {
	separator := lipgloss.
		NewStyle().
		Foreground(lipgloss.Color("#3C3C3C")).
		Render(" • ")

	content := fmt.Sprintf(
		"%s%s%.0fº%s%s",
		model.Mode,
		separator,
		model.Degrees,
		separator,
		model.Input,
	)

	style := lipgloss.
		NewStyle().
		Padding(1, 2).
		Render(content)

	return style
}

func (model Header) GetHeight() int {
	return lipgloss.Height(model.View())
}
