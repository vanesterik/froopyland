package footer

import (
	"charm.land/lipgloss/v2"
)

type Footer struct {
	Help string
}

func (model Footer) View() string {
	return lipgloss.
		NewStyle().
		Padding(1, 2).
		Render(model.Help)
}

func (model Footer) GetHeight() int {
	return lipgloss.Height(model.View())
}
