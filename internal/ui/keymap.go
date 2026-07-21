package ui

import "charm.land/bubbles/v2/key"

// KeyMap defines all key bindings shown in the help component.
type KeyMap struct {
	CursorUp    key.Binding
	CursorDown  key.Binding
	NextMode    key.Binding
	PrevMode    key.Binding
	SelectColor key.Binding
	InputColor  key.Binding
	Help        key.Binding
	Quit        key.Binding
}

func NewKeyMap() KeyMap {
	return KeyMap{
		CursorUp: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "up"),
		),
		CursorDown: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "down"),
		),
		PrevMode: key.NewBinding(
			key.WithKeys("left", "h", "pgup", "b", "u"),
			key.WithHelp("←/h/pgup", "prev mode"),
		),
		NextMode: key.NewBinding(
			key.WithKeys("right", "l", "pgdown", "f", "d"),
			key.WithHelp("→/l/pgdn", "next mode"),
		),
		SelectColor: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select color"),
		),
		InputColor: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "input color"),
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

// ShortHelp returns keybindings to be shown in the mini help view.
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.CursorUp, k.CursorDown, k.SelectColor, k.InputColor, k.Help, k.Quit}
}

// FullHelp returns keybindings for the expanded help view.
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.CursorUp, k.CursorDown, k.PrevMode, k.NextMode},
		{k.SelectColor},
		{k.InputColor},
		{k.Help, k.Quit},
	}
}
