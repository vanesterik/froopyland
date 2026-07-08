package ui

import (
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

func (m Model) updateFocusedInput(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.state.Width = msg.Width
		m.state.Height = msg.Height

		horizontalFrame, _ := m.styles.FrameSize()
		innerWidth := max(0, msg.Width-horizontalFrame)
		m.help.SetWidth(innerWidth)
		m.input.SetWidth(innerWidth)

	case tea.KeyPressMsg:
		// If the input is focused, we want to let it handle key presses first.
		if m.input.Focused() {
			// If the user presses "esc", we want to blur the input and return to the main view.
			if msg.String() == "esc" {
				m.input.Blur()
				return m, nil
			}
			// Otherwise, we let the input handle the key press.
			return m.updateFocusedInput(msg)
		}

		switch {
		case key.Matches(msg, m.keys.Color):
			m.input.Focus()
			return m, textinput.Blink
		case key.Matches(msg, m.keys.Help):
			m.help.Toggle()
		case key.Matches(msg, m.keys.Quit):
			return m, tea.Quit
		}
	}

	if m.input.Focused() {
		return m.updateFocusedInput(msg)
	}

	return m, nil
}
