package render

import (
	"fmt"
	"image"

	"colorgrade/internal/chart"
	"colorgrade/internal/color"
	"colorgrade/internal/pipeline"
)

var (
	red       = color.RGB{R: 235, G: 70, B: 60}
	blue      = color.RGB{R: 70, G: 130, B: 255}
	green     = color.RGB{R: 80, G: 220, B: 120}
	yellow    = color.RGB{R: 245, G: 220, B: 80}
	white     = color.RGB{R: 245, G: 245, B: 245}
	darkPanel = color.RGB{R: 18, G: 20, B: 24}
	gray      = color.RGB{R: 110, G: 110, B: 110}
)

// AnnotatedRaw overlays probes, skin box and exposure warnings on the frame.
func AnnotatedRaw(src *image.NRGBA, d *chart.Detection, skin pipeline.SkinStats,
	exp pipeline.ExposureStats, classes []color.ExposureClass) *image.NRGBA {
	out := cloneImage(src)
	overlayExposure(out, classes)
	annotateCard(out, d)
	if skin.Count > 0 {
		DrawRect(out, skin.BBox, green, 2)
		label(out, skin.BBox.X0, max(skin.BBox.Y0-16, 4), green,
			fmt.Sprintf("SKIN %d PX", skin.Count))
	}
	panel(out, []string{
		"RAW FRAME",
		fmt.Sprintf("HIGHLIGHT CLIP %.2F PCT", exp.HighlightPct),
		fmt.Sprintf("SHADOW CLIP %.2F PCT", exp.ShadowPct),
		fmt.Sprintf("MEAN LUMA %.3F", exp.MeanLuma),
	})
	return out
}

// CorrectedView overlays the same diagnostics on the white-balanced frame.
func CorrectedView(src *image.NRGBA, d *chart.Detection, skin pipeline.SkinStats,
	exp pipeline.ExposureStats, classes []color.ExposureClass,
	alpha float64, rG, gG, bG float64) *image.NRGBA {
	out := cloneImage(src)
	overlayExposure(out, classes)
	annotateCard(out, d)
	if skin.Count > 0 {
		DrawRect(out, skin.BBox, green, 2)
	}
	panel(out, []string{
		"CORRECTED PREVIEW",
		fmt.Sprintf("GAIN R %.3F G %.3F B %.3F", rG, gG, bG),
		fmt.Sprintf("PRODUCT GUARD ALPHA %.2F", alpha),
		fmt.Sprintf("HIGHLIGHT %.2F PCT  SHADOW %.2F PCT", exp.HighlightPct, exp.ShadowPct),
	})
	return out
}

// Heatmap renders per-patch Delta E against the ColorChecker reference.
func Heatmap(size image.Rectangle, d *chart.Detection) *image.NRGBA {
	out := image.NewNRGBA(size)
	fillRect(out, chart.Rect{X0: 0, Y0: 0, X1: size.Dx(), Y1: size.Dy()}, darkPanel)
	for i := range d.Patches {
		p := &d.Patches[i]
		switch p.Status {
		case chart.StatusOccluded:
			fillRect(out, p.Rect, gray)
			label(out, p.Rect.X0+3, p.Rect.Y0+3, white, "OCC")
		case chart.StatusGlare:
			fillRect(out, p.Rect, color.RGB{R: 200, G: 200, B: 200})
			label(out, p.Rect.X0+3, p.Rect.Y0+3, color.RGB{R: 20, G: 20, B: 20}, "GLARE")
		default:
			BlendRect(out, p.Rect, HeatColor(p.DeltaE), 0.92)
			txt := fmt.Sprintf("DE%.0F", p.DeltaE)
			label(out, p.Rect.X0+2, p.Rect.Y0+2, white, txt)
		}
		DrawRect(out, p.Rect, darkPanel, 1)
	}
	DrawRect(out, d.Frame, yellow, 2)
	panel(out, []string{
		"ERROR HEATMAP DELTA E 76",
		"BLUE LOW  RED HIGH  GRAY SKIP",
	})
	return out
}

func annotateCard(out *image.NRGBA, d *chart.Detection) {
	if d.Confidence == 0 {
		label(out, 12, 12, red, "COLOR CARD NOT FOUND")
		return
	}
	DrawRect(out, d.Frame, yellow, 2)
	for i := range d.Patches {
		p := &d.Patches[i]
		switch p.Status {
		case chart.StatusOccluded:
			DrawRect(out, p.Rect, red, 2)
		case chart.StatusGlare:
			DrawRect(out, p.Rect, blue, 2)
		default:
			DrawRect(out, p.Rect, green, 1)
		}
	}
	label(out, d.Frame.X0, max(d.Frame.Y0-16, 4), yellow,
		fmt.Sprintf("CARD %dx%d  SKIP %d", chart.Rows, chart.Cols,
			len(d.Patches)-len(d.ValidPatches())))
}

func overlayExposure(out *image.NRGBA, classes []color.ExposureClass) {
	w := out.Rect.Dx()
	for idx, c := range classes {
		if c == color.ExposureNormal {
			continue
		}
		x, y := idx%w, idx/w
		r := chart.Rect{X0: x, Y0: y, X1: x + 1, Y1: y + 1}
		if c == color.ExposureHighlight {
			BlendRect(out, r, red, 0.55)
		} else {
			BlendRect(out, r, blue, 0.55)
		}
	}
}

func panel(out *image.NRGBA, lines []string) {
	scale := 2
	h := len(lines)*16 + 8
	fillRect(out, chart.Rect{X0: 0, Y0: 0, X1: out.Rect.Dx(), Y1: h},
		color.RGB{R: 0, G: 0, B: 0})
	for i, line := range lines {
		DrawText(out, 8, 4+i*16, scale, white, line)
	}
}

func label(out *image.NRGBA, x, y int, c color.RGB, text string) {
	w := TextWidth(text, 1) + 6
	fillRect(out, chart.Rect{X0: x - 2, Y0: y - 2, X1: x + w, Y1: y + 11},
		color.RGB{R: 0, G: 0, B: 0})
	DrawText(out, x, y, 1, c, text)
}

func cloneImage(src *image.NRGBA) *image.NRGBA {
	dst := image.NewNRGBA(src.Rect)
	copy(dst.Pix, src.Pix)
	return dst
}
