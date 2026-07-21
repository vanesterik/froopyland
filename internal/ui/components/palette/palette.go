package palette

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/swatch"
)

type Palette struct {
	Colors        []string
	Height        int
	Offset        int
	SelectedIndex int
	Width         int
}

func (palette Palette) View() string {
	if palette.Height <= 0 || len(palette.Colors) == 0 {
		return ""
	}

	swatchHeight := 3
	visible := max(1, palette.Height/swatchHeight)

	selected := min(max(palette.SelectedIndex, 0), len(palette.Colors)-1)

	maxOffset := max(0, len(palette.Colors)-visible)
	offset := min(max(palette.Offset, 0), maxOffset)

	start := offset
	end := min(start+visible, len(palette.Colors))
	window := palette.Colors[start:end]

	swatches := make([]string, 0, len(window))
	for i, color := range window {
		globalIndex := start + i
		swatches = append(swatches, swatch.Swatch{
			Color:    color,
			Width:    palette.Width,
			Selected: globalIndex == selected,
		}.View())
	}

	view := lipgloss.JoinVertical(lipgloss.Top, swatches...)
	used := lipgloss.Height(view)
	if used < palette.Height {
		view += strings.Repeat("\n", palette.Height-used)
	}
	return view
}
