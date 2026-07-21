package help

import (
	"charm.land/bubbles/v2/help"
	"charm.land/lipgloss/v2"
)

type Help struct {
	Keys    help.KeyMap
	ShowAll bool
}

func (model Help) View() string {
	help := help.New()
	help.ShowAll = model.ShowAll

	style := lipgloss.
		NewStyle().
		Padding(1, 2).
		Render(help.View(model.Keys))

	return style
}

func (model Help) GetHeight() int {
	return lipgloss.Height(model.View())
}
