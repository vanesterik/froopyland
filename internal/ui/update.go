package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	"github.com/atotto/clipboard"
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
		if model.widgets.Input.Focused() {
			if msg.String() == "esc" {
				model.widgets.Input.Blur()
				return model, nil
			}
			if msg.String() == "enter" {
				model.widgets.Input.Blur()
				model.state.Color = "#" + model.widgets.Input.Value()
				model.state.PaletteIndex = model.indexOfColor(model.state.Color)
				model.clampPaletteWindow()
				return model, nil
			}
			return model.updateFocusedInput(msg)
		}

		switch {
		case key.Matches(msg, model.keys.InputColor):
			model.widgets.Input.Focus()
			return model, textinput.Blink

		case key.Matches(msg, model.keys.SelectColor):
			model.state.Color = model.paletteColors()[model.state.PaletteIndex]
			model.widgets.Input.SetValue(strings.TrimPrefix(model.state.Color, "#"))
			model.state.PaletteIndex = model.indexOfColor(model.state.Color)
			model.clampPaletteWindow()
			clipboard.WriteAll(model.state.Color)
			return model, nil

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
			model.widgets.Help.ShowAll = !model.widgets.Help.ShowAll

		case key.Matches(msg, model.keys.Quit):
			return model, tea.Quit
		}
	}

	if model.widgets.Input.Focused() {
		return model.updateFocusedInput(msg)
	}

	return model, nil
}

func (model Model) updateFocusedInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	model.widgets.Input, cmd = model.widgets.Input.Update(msg)

	value := model.widgets.Input.Value()
	cursor := model.widgets.Input.Position()

	var output []rune
	output = make([]rune, 0, len(value))
	newCursor := 0

	for index, char := range []rune(strings.ToLower(value)) {
		isHex := (char >= '0' && char <= '9') || (char >= 'a' && char <= 'f')
		if !isHex {
			continue
		}
		if len(output) >= 6 {
			break
		}
		output = append(output, char)
		if index < cursor {
			newCursor++
		}
	}

	normalized := string(output)
	if normalized != value {
		model.widgets.Input.SetValue(normalized)
		model.widgets.Input.SetCursor(newCursor)
	}

	return model, cmd
}

func (model Model) paletteColors() []string {
	switch model.state.ColorMode {
	case mode.Lightness:
		colors, _ := utils.GetLightnessRange(model.state.Color, model.state.Degrees)
		return colors
	case mode.Chroma:
		colors, _ := utils.GetChromaRange(model.state.Color, model.state.Degrees)
		return colors
	default:
		colors, _ := utils.GetHueRange(model.state.Color, model.state.Degrees)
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

func (model Model) indexOfColor(color string) int {
	for i, c := range model.paletteColors() {
		if c == color {
			return i
		}
	}
	return -1
}
