package ui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/mode"
	"github.com/vanesterik/froopyland/internal/utils"
)

func (model Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		model.state.ViewWidth = msg.Width
		model.state.ViewHeight = msg.Height
		model.clampPaletteWindow()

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

		case key.Matches(msg, model.keys.PreviousColor):
			model.state.PaletteIndex--
			model.clampPaletteWindow()

		case key.Matches(msg, model.keys.NextColor):
			model.state.PaletteIndex++
			model.clampPaletteWindow()

		case key.Matches(msg, model.keys.ToggleColorMode):
			model.state.ColorMode = mode.ToggleColorMode(model.state.ColorMode)
			model.clampPaletteWindow()

		case key.Matches(msg, model.keys.DecreaseDegrees):
			model.state.Degrees = max(model.state.Degrees-1.0, 1.0)
			model.clampPaletteWindow()

		case key.Matches(msg, model.keys.IncreaseDegrees):
			limit := model.colorModeLimit()
			model.state.Degrees = min(model.state.Degrees+1.0, limit)
			model.clampPaletteWindow()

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

func (model Model) updateFocusedInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	model.input, cmd = model.input.Update(msg)
	return model, cmd
}

func (model Model) paletteColors() []string {
	base := "#C0FFEE"

	switch model.state.ColorMode {
	case mode.Lightness:
		colors, _ := utils.GetLightnessRange(base, model.state.Degrees)
		return colors
	case mode.Chroma:
		colors, _ := utils.GetChromaRange(base, model.state.Degrees)
		return colors
	default:
		colors, _ := utils.GetHueRange(base, model.state.Degrees)
		return colors
	}
}

func (model *Model) clampPaletteWindow() {
	colors := model.paletteColors()
	colorCount := len(colors)
	if colorCount == 0 {
		model.state.PaletteIndex = 0
		model.state.PaletteOffset = 0
		return
	}

	model.state.PaletteIndex = min(max(model.state.PaletteIndex, 0), colorCount-1)

	swatchHeight := 3
	visible := max(1, model.state.ViewHeight/swatchHeight)
	maxOffset := max(0, colorCount-visible)
	model.state.PaletteOffset = min(max(model.state.PaletteOffset, 0), maxOffset)

	model.state.PaletteOffset = min(model.state.PaletteOffset, model.state.PaletteIndex)
	model.state.PaletteOffset = max(model.state.PaletteOffset, model.state.PaletteIndex-visible+swatchHeight)
}

func (model Model) colorModeLimit() float64 {
	switch model.state.ColorMode {
	case mode.Hue:
		return 360.0
	default:
		return 100.0
	}
}
