package help

import (
	"charm.land/bubbles/v2/help"
)

// Help wraps the bubbles help model so it can be managed as a component.
type Help struct {
	model help.Model
}

// New creates a new instance of the Help component.
func New() Help {
	return Help{model: help.New()}
}

// SetWidth sets the width of the help view.
func (f *Help) SetWidth(width int) {
	f.model.SetWidth(width)
}

// Toggle toggles the visibility of the help view.
func (f *Help) Toggle() {
	f.model.ShowAll = !f.model.ShowAll
}

// View returns the rendered help view based on the provided key mappings.
func (f Help) View(keys help.KeyMap) string {
	return f.model.View(keys)
}
