package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/header"
	"github.com/vanesterik/froopyland/internal/ui/components/help"
	"github.com/vanesterik/froopyland/internal/ui/components/palette"
)

func (model Model) View() tea.View {
	header := header.Header{
		Degrees:   model.state.Degrees,
		InputView: model.input.View(),
		Mode:      model.state.ColorMode,
	}

	help := help.Help{
		Keys:    model.keys,
		ShowAll: model.state.ShowFullHelp,
	}

	palette := palette.Palette{
		Colors:        model.paletteColors(),
		Height:        model.state.ViewHeight - header.GetHeight() - help.GetHeight(),
		Width:         model.state.ViewWidth,
		SelectedIndex: model.state.PaletteIndex,
		Offset:        model.state.PaletteOffset,
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header.View(),
		palette.View(),
		help.View(),
	)

	view := tea.NewView(content)
	view.AltScreen = true

	return view
}
