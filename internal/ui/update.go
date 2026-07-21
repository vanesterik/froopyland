package ui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/mode"
)

func (model Model) updateFocusedInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	model.input, cmd = model.input.Update(msg)
	return model, cmd
}

func (model Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		model.state.Width = msg.Width
		model.state.Height = msg.Height

	case tea.KeyPressMsg:
		// If the input is focused, we want to let it handle key presses first.
		if model.input.Focused() {
			// If the user presses "esc", we want to blur the input and return to the main view.
			if msg.String() == "esc" {
				model.input.Blur()
				return model, nil
			}
			// Otherwise, we let the input handle the key press.
			return model.updateFocusedInput(msg)
		}

		switch {
		case key.Matches(msg, model.keys.InputColor):
			model.input.Focus()
			return model, textinput.Blink
		case key.Matches(msg, model.keys.PrevMode):
			model.state.ColorMode = mode.PreviousColorMode(model.state.ColorMode)
		case key.Matches(msg, model.keys.NextMode):
			model.state.ColorMode = mode.NextColorMode(model.state.ColorMode)
		case key.Matches(msg, model.keys.Help):
			model.state.ShowFullHelp = !model.state.ShowFullHelp
		case key.Matches(msg, model.keys.Quit):
			return model, tea.Quit
		}
	}

	if model.input.Focused() {
		return model.updateFocusedInput(msg)
	}

	return model, nil
}
