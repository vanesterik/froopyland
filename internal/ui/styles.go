package ui

import (
	"charm.land/lipgloss/v2"
)

type Styles struct {
	Root lipgloss.Style
}

// NewStyles returns base app styles so layout remains consistent across redraws.
func NewStyles() Styles {
	return Styles{
		Root: lipgloss.NewStyle().Padding(1, 4),
	}
}

func (s Styles) FrameSize() (horizontal int, vertical int) {
	return s.Root.GetFrameSize()
}

func (s Styles) RootSized(width int, height int) lipgloss.Style {
	styled := s.Root.Width(width)
	if height > 0 {
		styled = styled.Height(height)
	}

	return styled
}
