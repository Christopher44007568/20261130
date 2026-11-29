package monitor

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
)

const (
	DefaultWidth  = 1280
	DefaultHeight = 720

	MinFocusM = 0.3
	MaxFocusM = 100.0
)

// Lens is a fixed-focal-length lens profile. Focal length belongs to the
// profile, so switching lenses can never retain the previous lens' value.
type Lens struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	FocalMM  float64 `json:"focalMm"`
	Aperture float64 `json:"aperture"`
}

var Lenses = []Lens{
	{ID: "prime32", Name: "PRIME 32", FocalMM: 32, Aperture: 1.8},
	{ID: "prime50", Name: "PRIME 50", FocalMM: 50, Aperture: 2.0},
	{ID: "prime85", Name: "PRIME 85", FocalMM: 85, Aperture: 2.8},
}

// Presets are the aspect ratios exposed by the monitor UI.
var Presets = []Aspect{
	{Label: "16:9", W: 16, H: 9},
	{Label: "2.39:1", W: 2.39, H: 1},
	{Label: "4:3", W: 4, H: 3},
	{Label: "1:1", W: 1, H: 1},
	{Label: "9:16", W: 9, H: 16},
}

// Aspect stores a display label and the ratio's width and height.
type Aspect struct {
	Label string  `json:"label"`
	W     float64 `json:"w"`
	H     float64 `json:"h"`
}

func (a Aspect) Ratio() float64 {
	if a.H == 0 {
		return 0
	}
	return a.W / a.H
}

func (a Aspect) String() string {
	if a.Label != "" {
		return a.Label
	}
	return FormatRatio(a.Ratio())
}

// Params is the complete input for one monitor render.
type Params struct {
	Width  int
	Height int
	Lens   Lens
	FocusM float64
	Aspect Aspect

	SafeFrame bool
	Thirds    bool
	Center    bool
	Mask      bool
}

// DefaultParams returns the monitor's initial 16:9 setup.
func DefaultParams() Params {
	return Params{
		Width:     DefaultWidth,
		Height:    DefaultHeight,
		Lens:      LensByID("prime50"),
		FocusM:    3,
		Aspect:    Presets[0],
		SafeFrame: true,
		Thirds:    true,
		Center:    true,
		Mask:      true,
	}
}

// LensByID returns the requested lens profile.
func LensByID(id string) Lens {
	if lens, ok := LookupLens(id); ok {
		return lens
	}
	return Lenses[1]
}

// LookupLens reports whether id names a known lens profile.
func LookupLens(id string) (Lens, bool) {
	for _, lens := range Lenses {
		if lens.ID == id {
			return lens, true
		}
	}
	return Lens{}, false
}

// LensIndex returns the 1-based position of a lens in the profile list.
func LensIndex(id string) int {
	for i, lens := range Lenses {
		if lens.ID == id {
			return i + 1
		}
	}
	return 2
}

// ParseAspect accepts 16:9, 2.39:1, 1.85, 16/9 and similar forms.
func ParseAspect(value string) (Aspect, error) {
	s := strings.TrimSpace(strings.ToLower(value))
	s = strings.TrimSuffix(s, ":1")
	s = strings.ReplaceAll(s, "/", ":")
	s = strings.ReplaceAll(s, "x", ":")
	if s == "" {
		return Aspect{}, errors.New("aspect ratio is empty")
	}

	var w, h float64
	var err error
	if strings.Contains(s, ":") {
		parts := strings.Split(s, ":")
		if len(parts) != 2 {
			return Aspect{}, fmt.Errorf("invalid aspect ratio %q", value)
		}
		w, err = strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		if err != nil {
			return Aspect{}, fmt.Errorf("invalid aspect width %q", parts[0])
		}
		h, err = strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err != nil {
			return Aspect{}, fmt.Errorf("invalid aspect height %q", parts[1])
		}
	} else {
		w, err = strconv.ParseFloat(s, 64)
		if err != nil {
			return Aspect{}, fmt.Errorf("invalid aspect ratio %q", value)
		}
		h = 1
	}
	if w <= 0 || h <= 0 || math.IsNaN(w) || math.IsNaN(h) || math.IsInf(w, 0) || math.IsInf(h, 0) {
		return Aspect{}, fmt.Errorf("aspect ratio must be positive")
	}
	ratio := w / h
	if ratio < 0.2 || ratio > 5 {
		return Aspect{}, fmt.Errorf("aspect ratio %.3f is outside 0.2..5.0", ratio)
	}
	if preset, ok := FindPreset(ratio); ok {
		return preset, nil
	}
	return Aspect{Label: FormatRatio(ratio), W: ratio, H: 1}, nil
}

// FindPreset returns the matching preset, if the ratio is one of the UI presets.
func FindPreset(ratio float64) (Aspect, bool) {
	for _, preset := range Presets {
		if math.Abs(preset.Ratio()-ratio) < 0.0005 {
			return preset, true
		}
	}
	return Aspect{}, false
}

// FormatRatio produces a compact human-readable ratio without trailing zeros.
func FormatRatio(ratio float64) string {
	if math.Abs(ratio-math.Round(ratio)) < 0.0005 {
		return fmt.Sprintf("%.0f:1", ratio)
	}
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", ratio), "0"), ".") + ":1"
}

// ParseFocus accepts a finite distance in metres or the word infinity.
func ParseFocus(value string) (float64, error) {
	s := strings.ToLower(strings.TrimSpace(value))
	s = strings.TrimSuffix(s, "m")
	if s == "" {
		return 0, errors.New("focus distance is empty")
	}
	if s == "inf" || s == "infinity" || s == "∞" {
		return math.Inf(1), nil
	}
	distance, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(distance) || math.IsInf(distance, 0) {
		return 0, fmt.Errorf("invalid focus distance %q", value)
	}
	if distance < MinFocusM {
		return MinFocusM, nil
	}
	if distance > MaxFocusM {
		return MaxFocusM, nil
	}
	return distance, nil
}

// FormatDistance renders metres consistently for UI and burned-in labels.
func FormatDistance(distance float64) string {
	if math.IsInf(distance, 1) {
		return "INF"
	}
	if distance < 10 {
		return fmt.Sprintf("%.2f M", distance)
	}
	return fmt.Sprintf("%.1f M", distance)
}
