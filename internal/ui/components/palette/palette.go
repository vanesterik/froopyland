package palette

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/vanesterik/froopyland/internal/ui/components/swatch"
)

type Palette string

func NewPalette(colors [][]string, width int) Palette {
	columnSpacing := len(colors) * 1
	columnWidth := width/len(colors) - columnSpacing

	maxRows := 0
	for _, col := range colors {
		if len(col) > maxRows {
			maxRows = len(col)
		}
	}

	var b strings.Builder
	for row := range maxRows {
		cells := make([]string, 0, len(colors))

		for col := range len(colors) {
			if row < len(colors[col]) {
				color := colors[col][row]
				cells = append(cells, swatch.New(color, columnWidth))
			}
		}

		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, cells...))
		b.WriteByte('\n')
	}

	return Palette(b.String())
}
