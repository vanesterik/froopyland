package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/textinput"
	"github.com/vanesterik/froopyland/internal/ui/components/mode"
)

type State struct {
	Color         string
	ColorMode     mode.ColorMode
	Degrees       float64
	PaletteIndex  int
	PaletteOffset int
	ShowFullHelp  bool
	ViewHeight    int
	ViewWidth     int
}

type Widgets struct {
	Help  help.Model
	Input textinput.Model
}

type Model struct {
	keys    KeyMap
	state   State
	widgets Widgets
}

func NewModel() Model {
	defaultColor := "#c0ffee"

	input := textinput.New()
	input.Placeholder = "Enter hex color (e.g., #c0ffee)"
	input.Prompt = "#"
	input.CharLimit = 6
	input.SetValue(strings.TrimPrefix(defaultColor, "#"))
	input.SetWidth(30)

	return Model{
		keys: NewKeyMap(),
		state: State{
			Color:        defaultColor,
			ColorMode:    mode.Lightness,
			Degrees:      5.0,
			ShowFullHelp: false,
		},
		widgets: Widgets{
			Help:  help.New(),
			Input: input,
		},
	}
}

func (model Model) Init() tea.Cmd {
	return nil
}
