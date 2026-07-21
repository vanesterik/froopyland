package ui

import "charm.land/bubbles/v2/key"

// KeyMap defines all key bindings shown in the help component.
type KeyMap struct {
	PreviousColor   key.Binding
	NextColor       key.Binding
	ToggleColorMode key.Binding
	SelectColor     key.Binding
	InputColor      key.Binding
	IncreaseDegrees key.Binding
	DecreaseDegrees key.Binding
	Help            key.Binding
	Quit            key.Binding
}

func NewKeyMap() KeyMap {
	return KeyMap{
		PreviousColor: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "color up"),
		),
		NextColor: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "color down"),
		),
		ToggleColorMode: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "toggle color mode"),
		),
		SelectColor: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select color"),
		),
		InputColor: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "input color"),
		),
		DecreaseDegrees: key.NewBinding(
			key.WithKeys("left", "h", "pgup", "b", "a"),
			key.WithHelp("←/h/pgup", "decrease degrees"),
		),
		IncreaseDegrees: key.NewBinding(
			key.WithKeys("right", "l", "pgdown", "f", "d"),
			key.WithHelp("→/l/pgdn", "increase degrees"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "esc", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),
	}
}

func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.PreviousColor, k.NextColor, k.SelectColor, k.InputColor, k.Help, k.Quit}
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.PreviousColor, k.NextColor},
		{k.ToggleColorMode, k.SelectColor},
		{k.InputColor},
		{k.Help, k.Quit},
	}
}
