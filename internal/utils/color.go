package utils

import (
	"fmt"
	"math"

	"github.com/lucasb-eyer/go-colorful"
)

func GetChromaRange(hex string, degrees float64) ([]string, error) {
	if degrees <= 0 || degrees > 100 {
		return nil, fmt.Errorf("degrees must be > 0 and <= 100")
	}

	color, err := colorful.Hex(hex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex color: %w", err)
	}

	hue, _, luminance := color.Hcl()

	steps := max(1, int(math.Floor(100.0/degrees)))
	out := make([]string, 0, steps+1)

	for index := range steps + 1 {
		chroma := min(100.0, float64(index)*degrees)
		next := colorful.Hcl(hue, chroma/100.0, luminance).Clamped()
		out = append(out, next.Hex())
	}

	return out, nil
}

func GetHueRange(hex string, degrees float64) ([]string, error) {
	if degrees <= 0 || degrees > 360 {
		return nil, fmt.Errorf("degrees must be > 0 and <= 360")
	}

	color, err := colorful.Hex(hex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex color: %w", err)
	}

	hue, saturation, luminance := color.Hsl()
	steps := max(1, int(math.Floor(360.0/degrees)))

	out := make([]string, 0, steps)
	for index := range steps {
		nextHue := math.Mod(hue+float64(index)*degrees, 360.0)
		next := colorful.Hsl(nextHue, saturation, luminance)
		out = append(out, next.Hex())
	}

	return out, nil
}

func GetLightnessRange(hex string, degrees float64) ([]string, error) {
	if degrees <= 0 || degrees > 100 {
		return nil, fmt.Errorf("degrees must be > 0 and <= 100")
	}

	color, err := colorful.Hex(hex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex color: %w", err)
	}

	hue, saturation, _ := color.Hsl()

	steps := max(1, int(math.Floor(100.0/degrees)))
	out := make([]string, 0, steps+1)

	for index := range steps + 1 {
		luminance := max(0.0, 100.0-float64(index)*degrees)
		next := colorful.Hsl(hue, saturation, luminance/100.0).Clamped()
		out = append(out, next.Hex())
	}

	return out, nil
}

func IsDarkColor(hex string) (bool, error) {
	color, err := colorful.Hex(hex)
	if err != nil {
		return false, fmt.Errorf("invalid hex color: %w", err)
	}

	// Convert to linear RGB and compute relative luminance. The numbers used here
	// are the standard coefficients for converting sRGB to linear RGB and then to
	// luminance.
	red, green, blue := color.LinearRgb()
	luminance := 0.2126*red + 0.7152*green + 0.0722*blue

	// WCAG crossover point where black/white contrast is equal. The threshold is
	// 0.179, which is derived from the formula for relative luminance.
	return luminance < 0.179, nil
}
