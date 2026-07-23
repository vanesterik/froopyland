package ui

import "charm.land/bubbles/v2/key"

// KeyMap defines all key bindings shown in the help component.
type KeyMap struct {
	PreviousColor   key.Binding
	NextColor       key.Binding
	IncreaseDegrees key.Binding
	DecreaseDegrees key.Binding

	ToggleColorMode key.Binding

	InputColor  key.Binding
	SelectColor key.Binding

	Help key.Binding
	Quit key.Binding
}

func NewKeyMap() KeyMap {
	return KeyMap{
		PreviousColor: key.NewBinding(
			key.WithKeys("up"),
			key.WithHelp("↑", "upward"),
		),
		NextColor: key.NewBinding(
			key.WithKeys("down"),
			key.WithHelp("↓", "downward"),
		),
		ToggleColorMode: key.NewBinding(
			key.WithKeys("t"),
			key.WithHelp("t", "toggle mode"),
		),
		SelectColor: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select"),
		),
		InputColor: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "input"),
		),
		DecreaseDegrees: key.NewBinding(
			key.WithKeys("left"),
			key.WithHelp("←", "decrease"),
		),
		IncreaseDegrees: key.NewBinding(
			key.WithKeys("right"),
			key.WithHelp("→", "increase"),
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
	return []key.Binding{
		k.PreviousColor,
		k.NextColor,
		k.InputColor,
		k.SelectColor,
		k.Help,
		k.Quit,
	}
}

func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.PreviousColor, k.NextColor, k.IncreaseDegrees, k.DecreaseDegrees},
		{k.ToggleColorMode},
		{k.InputColor, k.SelectColor},
		{k.Help, k.Quit},
	}
}
