// Package pipeline ties detection, white balance, statistics and rendering
// together into the frame grading pipeline.
package pipeline

import (
	"image"

	"colorgrade/internal/chart"
	"colorgrade/internal/color"
	"colorgrade/internal/wb"
)

// Apply produces a white-balanced copy of the frame in linear light.
func Apply(src *image.NRGBA, g wb.Gains) *image.NRGBA {
	dst := image.NewNRGBA(src.Rect)
	for i := 0; i < len(src.Pix); i += 4 {
		dst.Pix[i+0] = color.FromLinear(color.ToLinear(src.Pix[i+0]) * g.R)
		dst.Pix[i+1] = color.FromLinear(color.ToLinear(src.Pix[i+1]) * g.G)
		dst.Pix[i+2] = color.FromLinear(color.ToLinear(src.Pix[i+2]) * g.B)
		dst.Pix[i+3] = 255
	}
	return dst
}

// SkinStats summarizes the detected face/skin region.
type SkinStats struct {
	Count   int
	BBox    chart.Rect
	MeanRGB color.RGB
	MeanLab color.Lab
}

// SkinRegion classifies pixels with the skin rule, then keeps only large
// connected components so background grain cannot inflate the face box.
// The color card frame and its occluded cells are excluded explicitly.
func SkinRegion(img *image.NRGBA, d *chart.Detection) ([]bool, SkinStats) {
	w := img.Rect.Dx()
	h := img.Rect.Dy()
	mask := make([]bool, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if inCard(x, y, d) {
				continue
			}
			i := img.PixOffset(x, y)
			px := color.RGB{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2]}
			if color.IsSkin(px) {
				mask[y*w+x] = true
			}
		}
	}
	// Faces span tens of thousands of pixels; anything smaller is a card
	// patch, product detail or background grain and must be dropped.
	mask, _ = keepLargeComponents(mask, w, h, 3000)

	stats := SkinStats{BBox: chart.Rect{X0: w, Y0: h, X1: -1, Y1: -1}}
	var sumL, sumA, sumB float64
	var sr, sg, sb uint64
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if !mask[y*w+x] {
				continue
			}
			i := img.PixOffset(x, y)
			px := color.RGB{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2]}
			stats.Count++
			lab := color.ToLab(px)
			sumL += lab.L
			sumA += lab.A
			sumB += lab.B
			sr += uint64(px.R)
			sg += uint64(px.G)
			sb += uint64(px.B)
			if x < stats.BBox.X0 {
				stats.BBox.X0 = x
			}
			if y < stats.BBox.Y0 {
				stats.BBox.Y0 = y
			}
			if x+1 > stats.BBox.X1 {
				stats.BBox.X1 = x + 1
			}
			if y+1 > stats.BBox.Y1 {
				stats.BBox.Y1 = y + 1
			}
		}
	}
	if stats.Count > 0 {
		n := float64(stats.Count)
		stats.MeanLab = color.Lab{L: sumL / n, A: sumA / n, B: sumB / n}
		stats.MeanRGB = color.RGB{
			R: uint8(sr / uint64(stats.Count)),
			G: uint8(sg / uint64(stats.Count)),
			B: uint8(sb / uint64(stats.Count)),
		}
	}
	return mask, stats
}

// ExposureStats counts highlight and shadow clipping over the frame, skipping
// the color card so its white patch never masquerades as a clipped lamp.
type ExposureStats struct {
	HighlightCount int
	ShadowCount    int
	TotalCounted   int
	MeanLuma       float64
	HighlightPct   float64
	ShadowPct      float64
}

// Exposure scans the frame for clipping and overall exposure level.
func Exposure(img *image.NRGBA, d *chart.Detection) (ExposureStats, []color.ExposureClass) {
	w := img.Rect.Dx()
	h := img.Rect.Dy()
	classes := make([]color.ExposureClass, w*h)
	var s ExposureStats
	lumaSum := 0.0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if inCard(x, y, d) {
				classes[idx] = color.ExposureNormal
				continue
			}
			i := img.PixOffset(x, y)
			px := color.RGB{R: img.Pix[i], G: img.Pix[i+1], B: img.Pix[i+2]}
			s.TotalCounted++
			lumaSum += color.Luminance(px)
			switch color.ClassifyExposure(px) {
			case color.ExposureHighlight:
				s.HighlightCount++
				classes[idx] = color.ExposureHighlight
			case color.ExposureShadow:
				s.ShadowCount++
				classes[idx] = color.ExposureShadow
			}
		}
	}
	if s.TotalCounted > 0 {
		n := float64(s.TotalCounted)
		s.HighlightPct = 100 * float64(s.HighlightCount) / n
		s.ShadowPct = 100 * float64(s.ShadowCount) / n
		s.MeanLuma = lumaSum / n
	}
	return s, classes
}

// inCard reports whether a pixel lies on the color checker frame or any
// occluded/glare cell, so callers can exclude it from frame-wide statistics.
func inCard(x, y int, d *chart.Detection) bool {
	if d == nil || d.Confidence == 0 {
		return false
	}
	if d.Frame.Contains(x, y) {
		return true
	}
	return false
}
