package monitor

import (
	"image"
	"math"
)

// FitAspect returns the largest rectangle with the requested aspect ratio,
// centered inside bounds. The source image is never resampled by this helper.
func FitAspect(bounds image.Rectangle, ratio float64) image.Rectangle {
	if bounds.Empty() || ratio <= 0 || math.IsNaN(ratio) || math.IsInf(ratio, 0) {
		return image.Rectangle{}
	}
	bw := float64(bounds.Dx())
	bh := float64(bounds.Dy())
	fw := bw
	fh := fw / ratio
	if fh > bh {
		fh = bh
		fw = fh * ratio
	}
	w := int(math.Round(fw))
	h := int(math.Round(fh))
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	x := bounds.Min.X + (bounds.Dx()-w)/2
	y := bounds.Min.Y + (bounds.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// FrameRect applies monitor-safe padding and then fits the selected ratio.
// Changing only the ratio therefore scales the guide, while the plate stays
// fixed underneath.
func FrameRect(width, height int, ratio float64) image.Rectangle {
	if width <= 0 || height <= 0 {
		return image.Rectangle{}
	}
	insetX := int(math.Round(float64(width) * 0.045))
	insetY := int(math.Round(float64(height) * 0.045))
	bounds := image.Rect(insetX, insetY, width-insetX, height-insetY)
	return FitAspect(bounds, ratio)
}

// SafeRect centers a percentage safety guide inside frame.
func SafeRect(frame image.Rectangle, percent float64) image.Rectangle {
	if frame.Empty() || percent <= 0 {
		return image.Rectangle{}
	}
	if percent > 1 {
		percent /= 100
	}
	w := int(math.Round(float64(frame.Dx()) * percent))
	h := int(math.Round(float64(frame.Dy()) * percent))
	x := frame.Min.X + (frame.Dx()-w)/2
	y := frame.Min.Y + (frame.Dy()-h)/2
	return image.Rect(x, y, x+w, y+h)
}

// FocusScale maps focus distance onto a reciprocal scale, matching the
// compressed near-distance marks of a real follow-focus ring.
type FocusScale struct {
	Min float64
}

func NewFocusScale() FocusScale {
	return FocusScale{Min: MinFocusM}
}

func (s FocusScale) Position(distance float64) float64 {
	if distance < s.Min {
		distance = s.Min
	}
	near := 1 / s.Min
	if math.IsInf(distance, 1) || distance <= 0 {
		return 1
	}
	pos := (near - 1/distance) / near
	return clamp01(pos)
}

func (s FocusScale) Distance(position float64) float64 {
	position = clamp01(position)
	if position >= 0.99999 {
		return math.Inf(1)
	}
	near := 1 / s.Min
	return 1 / (near - position*near)
}

func clamp01(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}
