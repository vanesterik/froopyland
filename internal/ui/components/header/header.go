package header

import (
	"charm.land/lipgloss/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/mode"
)

type Header struct {
	InputView string
	Mode      mode.ColorMode
}

func (model Header) View() string {
	style := lipgloss.
		NewStyle().
		Padding(1, 2).
		Render(string(model.Mode) + " / " + model.InputView)

	return style
}

func (model Header) GetHeight() int {
	return lipgloss.Height(model.View())
}
