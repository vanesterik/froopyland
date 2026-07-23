package ui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/footer"
	"github.com/vanesterik/froopyland/internal/ui/components/header"
	"github.com/vanesterik/froopyland/internal/ui/components/palette"
)

func (model Model) View() tea.View {
	header := header.Header{
		Color:   model.state.Color,
		Degrees: model.state.Degrees,
		Input:   model.widgets.Input.View(),
		Mode:    model.state.ColorMode,
	}

	footer := footer.Footer{
		Help: model.widgets.Help.View(model.keys),
	}

	palette := palette.Palette{
		Colors:        model.paletteColors(),
		Height:        model.state.ViewHeight - header.GetHeight() - footer.GetHeight(),
		Width:         model.state.ViewWidth,
		SelectedIndex: model.state.PaletteIndex,
		Offset:        model.state.PaletteOffset,
	}

	content := lipgloss.JoinVertical(
		lipgloss.Left,
		header.View(),
		palette.View(),
		footer.View(),
	)

	view := tea.NewView(content)
	view.AltScreen = true

	return view
}
