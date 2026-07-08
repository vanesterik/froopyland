package ui

import (
	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/textinput"
	"github.com/vanesterik/froopyland/internal/ui/components/help"
	"github.com/vanesterik/froopyland/internal/ui/components/input"
)

type State struct {
	Width  int
	Height int
}

// Model orchestrates app state, feature updates, and rendering.
type Model struct {
	help   help.Help
	input  textinput.Model
	keys   KeyMap
	state  State
	styles Styles
}

func NewModel() Model {
	return Model{
		help:   help.New(),
		input:  input.New(),
		keys:   NewKeyMap(),
		state:  State{},
		styles: NewStyles(),
	}
}

func (m Model) Init() tea.Cmd {
	return textinput.Blink
}
