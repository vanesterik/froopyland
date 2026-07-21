package utils

import "testing"

func TestGetStepRange(t *testing.T) {
	tests := []struct {
		name      string
		size      float64
		total     float64
		entry     float64
		wantRange []float64
		wantErr   bool
	}{
		{
			name:      "basic case",
			size:      10,
			total:     100,
			entry:     30,
			wantRange: []float64{30, 40, 50, 60, 70, 80, 90, 0, 10, 20},
			wantErr:   false,
		},
		{
			name:      "entry not in range",
			size:      10,
			total:     100,
			entry:     105,
			wantRange: []float64{0, 10, 20, 30, 40, 50, 60, 70, 80, 90},
			wantErr:   false,
		},
		{
			name:      "total less than size",
			size:      10,
			total:     5,
			entry:     0,
			wantRange: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRange, err := GetStepRange(tt.size, tt.total, tt.entry)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetStepRange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !equalFloatSlices(gotRange, tt.wantRange) {
				t.Errorf("GetStepRange() got = %v, want %v", gotRange, tt.wantRange)
			}
		})
	}
}

func equalFloatSlices(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestGetHueRange(t *testing.T) {
	tests := []struct {
		name      string
		hex       string
		degrees   float64
		wantRange []string
		wantErr   bool
	}{
		{
			name:      "basic case",
			hex:       "#FF0000",
			degrees:   60,
			wantRange: []string{"#ff0000", "#ffff00", "#00ff00", "#00ffff", "#0000ff", "#ff00ff"},
			wantErr:   false,
		},
		{
			name:      "invalid hex",
			hex:       "#GGGGGG",
			degrees:   60,
			wantRange: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRange, err := GetHueRange(tt.hex, tt.degrees)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetHueRange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !equalStringSlices(gotRange, tt.wantRange) {
				t.Errorf("GetHueRange() got = %v, want %v", gotRange, tt.wantRange)
			}
		})
	}
}

func TestGetLightnessRange(t *testing.T) {
	tests := []struct {
		name      string
		hex       string
		degrees   float64
		wantRange []string
		wantErr   bool
	}{
		{
			name:      "basic case",
			hex:       "#FF0000",
			degrees:   20,
			wantRange: []string{"#000000", "#660000", "#cc0000", "#ff3333", "#ff9999"},
			wantErr:   false,
		},
		{
			name:      "invalid hex",
			hex:       "#GGGGGG",
			degrees:   20,
			wantRange: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRange, err := GetLightnessRange(tt.hex, tt.degrees)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetLightnessRange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !equalStringSlices(gotRange, tt.wantRange) {
				t.Errorf("GetLightnessRange() got = %v, want %v", gotRange, tt.wantRange)
			}
		})
	}
}

func TestGetChromaRange(t *testing.T) {
	tests := []struct {
		name      string
		hex       string
		degrees   float64
		wantRange []string
		wantErr   bool
	}{
		{
			name:      "basic case",
			hex:       "#FF0000",
			degrees:   20,
			wantRange: []string{"#808080", "#996666", "#b34d4d", "#cc3333", "#e61919"},
			wantErr:   false,
		},
		{
			name:      "invalid hex",
			hex:       "#GGGGGG",
			degrees:   20,
			wantRange: nil,
			wantErr:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotRange, err := GetChromaRange(tt.hex, tt.degrees)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetChromaRange() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !equalStringSlices(gotRange, tt.wantRange) {
				t.Errorf("GetChromaRange() got = %v, want %v", gotRange, tt.wantRange)
			}
		})
	}
}

func equalStringSlices(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
