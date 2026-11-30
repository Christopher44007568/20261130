package main

import (
	"fmt"
	"image"
	"image/draw"
	"math"
	"os"
	"sort"
)

func thicknessColor(t float64) [3]float64 {
	stops := []struct {
		t float64
		c [3]float64
	}{
		{0.00, rgb(0.018, 0.026, 0.028)},
		{0.18, rgb(0.035, 0.120, 0.115)},
		{0.42, rgb(0.070, 0.310, 0.250)},
		{0.68, rgb(0.250, 0.590, 0.400)},
		{0.88, rgb(0.700, 0.810, 0.510)},
		{1.00, rgb(0.930, 0.940, 0.690)},
	}
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].t {
			a, b := stops[i-1], stops[i]
			return mixColor(a.c, b.c, (t-a.t)/(b.t-a.t))
		}
	}
	return stops[len(stops)-1].c
}

func humidityColor(w float64) [3]float64 {
	stops := []struct {
		w float64
		c [3]float64
	}{
		{0.00, rgb(0.010, 0.025, 0.040)},
		{0.28, rgb(0.015, 0.100, 0.145)},
		{0.55, rgb(0.040, 0.300, 0.370)},
		{0.78, rgb(0.240, 0.610, 0.660)},
		{1.00, rgb(0.820, 0.940, 0.900)},
	}
	for i := 1; i < len(stops); i++ {
		if w <= stops[i].w {
			a, b := stops[i-1], stops[i]
			return mixColor(a.c, b.c, (w-a.w)/(b.w-a.w))
		}
	}
	return stops[len(stops)-1].c
}

func materialColor(m Material) [3]float64 {
	switch m {
	case MaterialDeepPatina:
		return rgb(0.035, 0.300, 0.240)
	case MaterialThinPatina:
		return rgb(0.420, 0.720, 0.490)
	case MaterialExposedMetal:
		return rgb(0.760, 0.390, 0.150)
	case MaterialInscription:
		return rgb(0.200, 0.115, 0.060)
	default:
		return rgb(0.920, 0.760, 0.290)
	}
}

func renderPatinaMap(g *FieldGrid) *image.RGBA {
	img := newCanvas(g.W, g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			s := g.At(x, y)
			n := g.NormalXY(x, y, 105)
			shadeAmt := 0.87 + 0.13*math.Max(dot(n, lightKey), 0)
			c := thicknessColor(clamp01(s.Patina))
			for i := range c {
				c[i] *= shadeAmt
			}
			edge := math.Abs(math.Mod(s.Patina*5, 1) - 0.5)
			if edge > 0.475 && s.Patina > 0.04 {
				c = mixColor(c, rgb(0.72, 0.84, 0.66), 0.20)
			}
			setPixel(img, x, y, c)
		}
	}
	return img
}

func renderHumidityMap(g *FieldGrid) *image.RGBA {
	img := newCanvas(g.W, g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			s := g.At(x, y)
			n := g.NormalXY(x, y, 60)
			c := humidityColor(s.Wet)
			shadeAmt := 0.90 + 0.10*math.Max(dot(n, lightFill), 0)
			for i := range c {
				c[i] *= shadeAmt
			}
			edge := math.Abs(math.Mod(s.Wet*8, 1) - 0.5)
			if edge > 0.48 {
				c = mixColor(c, rgb(0.60, 0.82, 0.85), 0.13)
			}
			setPixel(img, x, y, c)
		}
	}
	return img
}

func renderBaseMetal(g *FieldGrid) *image.RGBA {
	img := newCanvas(g.W, g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			s := g.At(x, y)
			n := g.NormalXY(x, y, 145)
			setPixel(img, x, y, toneMap(shade(s, n, true)))
		}
	}
	return img
}

func renderPanorama(g *FieldGrid) *image.RGBA {
	img := newCanvas(g.W, g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			s := g.At(x, y)
			n := g.NormalXY(x, y, 150)
			setPixel(img, x, y, toneMap(shade(s, n, false)))
		}
	}
	return img
}

func renderCloseup(g *FieldGrid) *image.RGBA {
	img := newCanvas(g.W, g.H)
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			s := g.At(x, y)
			n := g.NormalXY(x, y, 125)
			c := toneMap(shade(s, n, false))
			dx, dy := (float64(x)/float64(g.W)-0.5)*2, (float64(y)/float64(g.H)-0.5)*2
			vig := 1 - 0.16*smoothstep(0.72, 1.40, dx*dx*0.55+dy*dy*0.65)
			for i := range c {
				c[i] *= vig
			}
			setPixel(img, x, y, c)
		}
	}
	return img
}

type classStats struct {
	label string
	count int
}

func materialStatistics(g *FieldGrid) []classStats {
	counts := make([]int, len(materialNames))
	for y := 0; y < g.H; y++ {
		for x := 0; x < g.W; x++ {
			counts[classify(g.At(x, y))]++
		}
	}
	out := make([]classStats, len(materialNames))
	for i, name := range materialNames {
		out[i] = classStats{label: name, count: counts[i]}
	}
	return out
}

func writeCoverage(path string, stats []classStats, total int) error {
	lines := "Bronze vessel material zone coverage\n"
	lines += "sampled over the full unwrapped cylinder surface\n"
	for _, s := range stats {
		pct := 100 * float64(s.count) / float64(total)
		lines += fmt.Sprintf("%-24s %5.1f PCT\n", s.label, pct)
	}
	return os.WriteFile(path, []byte(lines), 0o644)
}

func renderMaterialMap(g *FieldGrid, w, h int) *image.RGBA {
	img := newCanvas(w, h)
	for y := 0; y < h; y++ {
		v := (float64(y) + 0.5) / float64(h)
		for x := 0; x < w; x++ {
			u := (float64(x) + 0.5) / float64(w)
			s := g.Sample(u, v)
			c := materialColor(classify(s))
			setPixel(img, x, y, c)
		}
	}
	return img
}

func composeMaterialSheet(g *FieldGrid, stats []classStats) *image.RGBA {
	const mapW, mapH, legendW = 1400, 700, 250
	img := newCanvas(mapW+legendW, mapH)
	fillRect(img, 0, 0, mapW+legendW, mapH, rgb(0.018, 0.025, 0.026))
	zoneMap := renderMaterialMap(g, mapW, mapH)
	draw.Draw(img, image.Rect(0, 0, mapW, mapH), zoneMap, image.Point{}, draw.Src)

	fillRect(img, mapW, 0, mapW+2, mapH, rgb(0.43, 0.33, 0.16))
	title := rgb(0.88, 0.81, 0.59)
	muted := rgb(0.43, 0.50, 0.46)
	drawText(img, mapW+24, 30, "MATERIAL ZONES", 2, title)
	fillRect(img, mapW+24, 53, mapW+216, 55, rgb(0.38, 0.30, 0.15))
	total := g.W * g.H
	for i, s := range stats {
		label := s.label
		if label == "INSCRIPTION GROOVE" {
			label = "INSCRIPTION"
		}
		y := 94 + i*94
		fillRect(img, mapW+24, y, mapW+62, y+38, materialColor(Material(i)))
		fillRect(img, mapW+24, y, mapW+62, y+1, rgb(0.12, 0.14, 0.12))
		drawText(img, mapW+76, y+1, label, 1, title)
		pct := 100 * float64(s.count) / float64(total)
		drawText(img, mapW+76, y+18, fmt.Sprintf("%.1f PCT", pct), 1, muted)
	}
	drawText(img, mapW+24, 614, "UNWRAPPED CYLINDER", 1, muted)
	drawText(img, mapW+24, 634, "U = 0 / 1 SEAM", 1, muted)
	drawText(img, mapW+24, 654, "V = 0 TOP", 1, muted)
	return img
}

func sortedStats(stats []classStats) []classStats {
	out := append([]classStats(nil), stats...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].label < out[j].label })
	return out
}
