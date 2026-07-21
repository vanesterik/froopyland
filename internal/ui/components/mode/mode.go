package mode

type ColorMode string

const (
	Hue       ColorMode = "Hue"
	Chroma    ColorMode = "Chroma"
	Lightness ColorMode = "Lightness"
)

var allColorModes = []ColorMode{
	Hue,
	Chroma,
	Lightness,
}

func NextColorMode(current ColorMode) ColorMode {
	for index, mode := range allColorModes {
		if mode == current {
			return allColorModes[(index+1)%len(allColorModes)]
		}
	}
	return Hue
}

func PreviousColorMode(current ColorMode) ColorMode {
	for index, mode := range allColorModes {
		if mode == current {
			return allColorModes[(index-1+len(allColorModes))%len(allColorModes)]
		}
	}
	return Hue
}
