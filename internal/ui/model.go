package ui

import (
	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/textinput"
	"github.com/vanesterik/froopyland/internal/ui/components/input"
	"github.com/vanesterik/froopyland/internal/ui/components/mode"
)

type State struct {
	ColorMode     mode.ColorMode
	Degrees       float64
	PaletteIndex  int
	PaletteOffset int
	ShowFullHelp  bool
	ViewHeight    int
	ViewWidth     int
}

type Model struct {
	input textinput.Model
	keys  KeyMap
	state State
}

func NewModel() Model {
	return Model{
		input: input.New(),
		keys:  NewKeyMap(),
		state: State{
			ColorMode:    mode.Lightness,
			Degrees:      5.0,
			ShowFullHelp: false,
		},
	}
}

func (model Model) Init() tea.Cmd {
	return textinput.Blink
}
