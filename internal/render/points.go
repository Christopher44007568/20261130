package render

import (
	"regtool/internal/cloud"
	"regtool/internal/geom"
)

// PointStyle selects how scan points are colored.
type PointStyle int

const (
	StyleRawRGB PointStyle = iota
	StyleConfidence
	StyleDeviation
)

// DrawPoints projects every scan point onto the canvas. Points use small
// 2x2 squares without depth buffering so the scan layer stays visible on
// top of the BIM surfaces; BIM faces are drawn first.
func (fb *Framebuffer) DrawPoints(c *cloud.PointCloud, cam Camera, style PointStyle, devScale float64) {
	for _, p := range c.Points {
		x, y, _ := cam.Project(p.Pos, fb.W, fb.H)
		col := pointColor(p, style, devScale)
		for dx := -1; dx <= 0; dx++ {
			for dy := -1; dy <= 0; dy++ {
				fb.SetPixel(x+dx, y+dy, col)
			}
		}
	}
}

func pointColor(p *cloud.Point, style PointStyle, devScale float64) [3]float64 {
	switch style {
	case StyleConfidence:
		return ConfidenceColor(p.Confidence)
	case StyleDeviation:
		return DeviationColor(p.Deviation, devScale)
	default:
		if p.RGB == [3]float64{} {
			return [3]float64{0.95, 0.55, 0.15} // default scan orange
		}
		return p.RGB
	}
}

// DrawPointAt is a helper for single-marker overlays.
func (fb *Framebuffer) DrawPointAt(p geom.Vec3, cam Camera, col [3]float64) {
	x, y, _ := cam.Project(p, fb.W, fb.H)
	for dx := -2; dx <= 2; dx++ {
		for dy := -2; dy <= 2; dy++ {
			if dx*dx+dy*dy <= 4 {
				fb.SetPixel(x+dx, y+dy, col)
			}
		}
	}
}
