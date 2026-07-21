package palette

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/mode"
	"github.com/vanesterik/froopyland/internal/ui/components/swatch"
	"github.com/vanesterik/froopyland/internal/utils"
)

type Palette struct {
	Color     string
	Degrees   float64
	ColorMode mode.ColorMode
	Height    int
	Width     int
}

func (palette Palette) View() string {
	switch palette.ColorMode {
	case mode.Lightness:
		lightnessRange, _ := utils.GetLightnessRange(palette.Color, palette.Degrees)
		return render(lightnessRange, palette.Width, palette.Height)

	case mode.Chroma:
		chromaRange, _ := utils.GetChromaRange(palette.Color, palette.Degrees)
		return render(chromaRange, palette.Width, palette.Height)

	case mode.Hue:
		fallthrough
	default:
		hueRange, _ := utils.GetHueRange(palette.Color, palette.Degrees)
		return render(hueRange, palette.Width, palette.Height)
	}
}

func render(colors []string, width int, height int) string {
	if height <= 0 || len(colors) == 0 {
		return ""
	}

	swatchHeight := 3
	swatchAmount := min(height/swatchHeight, len(colors))
	colors = colors[:swatchAmount]

	swatches := make([]string, 0, len(colors))
	for index, color := range colors {
		swatches = append(swatches, swatch.Swatch{
			Color:    color,
			Width:    width,
			Selected: index == 0,
		}.View())
	}

	palette := lipgloss.JoinVertical(lipgloss.Top, swatches...)

	usedHeight := lipgloss.Height(palette)
	if usedHeight < height {
		remainingHeight := height - usedHeight
		palette += strings.Repeat("\n", remainingHeight)
	}

	return palette
}
