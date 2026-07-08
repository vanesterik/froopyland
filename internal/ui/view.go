package ui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/palette"
)

func (m Model) View() tea.View {
	// horizontalFrame, _ := m.styles.FrameSize()
	input := m.input.View()
	help := m.help.View(m.keys)
	palette := palette.NewPalette([][]string{
		{"#FF9800", "#FFB300", "#FFC107", "#FFD54F", "#FFE082", "#FFECB3", "#FFF8E1"},
		{"#FF9800", "#FFB300", "#FFC107", "#FFD54F", "#FFE082", "#FFECB3", "#FFF8E1"},
		{"#FF9800", "#FFB300", "#FFC107", "#FFD54F", "#FFE082", "#FFECB3", "#FFF8E1"},
	}, m.state.Width)

	var b strings.Builder
	b.WriteString(input)
	b.WriteString("\n\n")
	b.WriteString(string(palette))
	b.WriteString("\n")
	b.WriteString(help)

	// _, verticalFrame := m.styles.FrameSize()
	// innerHeight := max(0, m.state.Height-verticalFrame)
	// availableHeight := max(0, innerHeight-strings.Count(input, "\n")-strings.Count(help, "\n")-3)
	// content := input + "\n" + strings.Repeat("\n", availableHeight) + "\n" + help

	rootStyle := m.styles.RootSized(m.state.Width, m.state.Height)
	v := tea.NewView(rootStyle.Render(b.String()))
	v.AltScreen = true
	return v
}
