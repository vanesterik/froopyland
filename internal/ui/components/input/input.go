package input

import (
	"charm.land/bubbles/v2/textinput"
)

func New() textinput.Model {
	m := textinput.New()
	m.Placeholder = "Enter hex color (e.g., #C0FFEE)"
	m.Prompt = ""
	m.SetWidth(30)

	return m
}
