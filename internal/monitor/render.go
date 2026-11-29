package monitor

import (
	"image"
	"image/color"
	"math"
)

// Normalize fills in safe defaults and keeps render dimensions bounded.
func (p Params) Normalize() Params {
	if p.Width <= 0 {
		p.Width = DefaultWidth
	}
	if p.Height <= 0 {
		p.Height = DefaultHeight
	}
	p.Width = clampInt(p.Width, 480, 3840)
	p.Height = clampInt(p.Height, 270, 2160)

	if p.Lens.ID == "" || p.Lens.FocalMM <= 0 {
		p.Lens = LensByID("prime50")
	}
	if p.FocusM < MinFocusM || math.IsNaN(p.FocusM) {
		p.FocusM = 3
	}
	if !math.IsInf(p.FocusM, 1) && p.FocusM > MaxFocusM {
		p.FocusM = MaxFocusM
	}
	if p.Aspect.Ratio() <= 0 || math.IsNaN(p.Aspect.Ratio()) {
		p.Aspect = Presets[0]
	}
	return p
}

// RenderOriginal returns the clean plate with no monitoring graphics.
func RenderOriginal(params Params, source image.Image) *image.RGBA {
	params = params.Normalize()
	dst := image.NewRGBA(image.Rect(0, 0, params.Width, params.Height))
	blitCover(dst, plate(params, source))
	return dst
}

// RenderMonitor returns the plate with the selected aspect mask, frame
// guides, lens data and follow-focus ruler composited over it.
func RenderMonitor(params Params, source image.Image) *image.RGBA {
	params = params.Normalize()
	dst := image.NewRGBA(image.Rect(0, 0, params.Width, params.Height))
	blitCover(dst, plate(params, source))

	frame := FrameRect(params.Width, params.Height, params.Aspect.Ratio())
	if params.Mask {
		maskOutside(dst, frame)
	}
	drawMonitorHUD(dst, frame, params)
	return dst
}

func plate(params Params, source image.Image) image.Image {
	if source != nil && source.Bounds().Dx() > 0 && source.Bounds().Dy() > 0 {
		return source
	}
	return RenderScene(params.Width, params.Height)
}

func maskOutside(dst *image.RGBA, frame image.Rectangle) {
	alphaMask := color.RGBA{0, 0, 0, 255}
	fillOpaque(dst, image.Rect(0, 0, dst.Rect.Dx(), frame.Min.Y), alphaMask)
	fillOpaque(dst, image.Rect(0, frame.Max.Y, dst.Rect.Dx(), dst.Rect.Dy()), alphaMask)
	fillOpaque(dst, image.Rect(0, frame.Min.Y, frame.Min.X, frame.Max.Y), alphaMask)
	fillOpaque(dst, image.Rect(frame.Max.X, frame.Min.Y, dst.Rect.Dx(), frame.Max.Y), alphaMask)
}

// blitCover paints source over the full canvas, preserving its aspect ratio.
// The plate itself is not warped when the monitoring frame changes ratio.
func blitCover(dst *image.RGBA, source image.Image) {
	srcBounds := source.Bounds()
	srcW, srcH := srcBounds.Dx(), srcBounds.Dy()
	dstW, dstH := dst.Rect.Dx(), dst.Rect.Dy()
	if srcW <= 0 || srcH <= 0 || dstW <= 0 || dstH <= 0 {
		return
	}
	scale := math.Max(float64(dstW)/float64(srcW), float64(dstH)/float64(srcH))
	cropW := float64(dstW) / scale
	cropH := float64(dstH) / scale
	offsetX := (float64(srcW) - cropW) / 2
	offsetY := (float64(srcH) - cropH) / 2

	if srcW == dstW && srcH == dstH {
		for y := 0; y < dstH; y++ {
			for x := 0; x < dstW; x++ {
				dst.Set(x, y, source.At(srcBounds.Min.X+x, srcBounds.Min.Y+y))
			}
		}
		return
	}
	for y := 0; y < dstH; y++ {
		sy := srcBounds.Min.Y + int(offsetY+float64(y)/scale)
		if sy >= srcBounds.Max.Y {
			sy = srcBounds.Max.Y - 1
		}
		for x := 0; x < dstW; x++ {
			sx := srcBounds.Min.X + int(offsetX+float64(x)/scale)
			if sx >= srcBounds.Max.X {
				sx = srcBounds.Max.X - 1
			}
			dst.Set(x, y, source.At(sx, sy))
		}
	}
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}
