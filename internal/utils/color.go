package utils

import (
	"errors"
	"fmt"
	"math"

	"github.com/lucasb-eyer/go-colorful"
)

func GetStepRange(size, total, entry float64) ([]float64, error) {
	if total < size {
		return nil, errors.New("total must be greater than size")
	}

	steps := int(math.Floor(total / size))
	rng := make([]float64, 0, steps)
	for i := range steps {
		rng = append(rng, float64(i)*size)
	}

	index := -1
	for i, v := range rng {
		if v == entry {
			index = i
			break
		}
	}

	if index == -1 {
		out := make([]float64, len(rng))
		copy(out, rng)
		return out, nil
	}

	out := append([]float64{}, rng[index:]...)
	out = append(out, rng[:index]...)
	return out, nil
}

func GetHueRange(hex string, degrees float64) ([]string, error) {
	c, err := colorful.Hex(hex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex color: %w", err)
	}

	h, s, l := c.Hsl()
	rangeValues, err := GetStepRange(degrees, 360, h)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(rangeValues))
	for _, step := range rangeValues {
		next := colorful.Hsl(step, s, l)
		out = append(out, next.Hex())
	}
	return out, nil
}

func GetLightnessRange(hex string, degrees float64) ([]string, error) {
	c, err := colorful.Hex(hex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex color: %w", err)
	}

	h, s, l := c.Hsl()
	lPercent := l * 100

	rangeValues, err := GetStepRange(degrees, 100, lPercent)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(rangeValues))
	for _, step := range rangeValues {
		next := colorful.Hsl(h, s, step/100)
		out = append(out, next.Hex())
	}
	return out, nil
}

func GetChromaRange(hex string, degrees float64) ([]string, error) {
	c, err := colorful.Hex(hex)
	if err != nil {
		return nil, fmt.Errorf("invalid hex color: %w", err)
	}

	h, chroma, l := c.Hcl()
	cPercent := chroma * 100

	rangeValues, err := GetStepRange(degrees, 100, cPercent)
	if err != nil {
		return nil, err
	}

	out := make([]string, 0, len(rangeValues))
	for _, step := range rangeValues {
		next := colorful.Hcl(h, step/100, l)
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
