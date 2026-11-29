package main

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"net/http"
	"strconv"
	"sync"
)

type renderMode string

const (
	modeMIP    renderMode = "mip"
	modeDepth  renderMode = "depth"
	modeVolume renderMode = "volume"
)

type viewport struct {
	Mode    renderMode
	Size    int
	Zoom    float64
	CenterX float64
	CenterY float64
}

type renderCache struct {
	mu      sync.Mutex
	max     int
	entries map[string][]byte
	order   []string
}

func newRenderCache(maxEntries int) *renderCache {
	return &renderCache{
		max:     maxEntries,
		entries: make(map[string][]byte),
	}
}

func (c *renderCache) get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	data, ok := c.entries[key]
	return data, ok
}

func (c *renderCache) put(key string, data []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, exists := c.entries[key]; exists {
		return
	}
	if len(c.order) >= c.max {
		oldest := c.order[0]
		c.order = c.order[1:]
		delete(c.entries, oldest)
	}
	c.entries[key] = data
	c.order = append(c.order, key)
}

func (s *server) handleRender(w http.ResponseWriter, r *http.Request) {
	view, err := parseViewport(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	key := fmt.Sprintf("%s/%d/%.5f/%.5f/%.5f", view.Mode, view.Size, view.Zoom, view.CenterX, view.CenterY)
	if data, ok := s.cache.get(key); ok {
		writePNG(w, data)
		return
	}

	img := s.volume.render(view)
	var buffer bytes.Buffer
	encoder := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := encoder.Encode(&buffer, img); err != nil {
		http.Error(w, "could not encode image", http.StatusInternalServerError)
		return
	}
	data := buffer.Bytes()
	s.cache.put(key, data)
	writePNG(w, data)
}

func writePNG(w http.ResponseWriter, data []byte) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}

func parseViewport(r *http.Request) (viewport, error) {
	query := r.URL.Query()
	view := viewport{
		Mode:    renderMode(query.Get("mode")),
		Size:    560,
		Zoom:    1,
		CenterX: 0.5,
		CenterY: 0.5,
	}
	if view.Mode != modeMIP && view.Mode != modeDepth && view.Mode != modeVolume {
		return view, errors.New("mode must be mip, depth or volume")
	}
	if raw := query.Get("size"); raw != "" {
		size, err := strconv.Atoi(raw)
		if err != nil {
			return view, errors.New("size must be an integer")
		}
		view.Size = clampInt(size, 240, 960)
	}
	if raw := query.Get("zoom"); raw != "" {
		zoom, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(zoom) || math.IsInf(zoom, 0) {
			return view, errors.New("zoom must be a finite number")
		}
		view.Zoom = clampFloat(zoom, 1, 8)
	}
	if raw := query.Get("cx"); raw != "" {
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return view, errors.New("cx must be a finite number")
		}
		view.CenterX = value
	}
	if raw := query.Get("cy"); raw != "" {
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return view, errors.New("cy must be a finite number")
		}
		view.CenterY = value
	}

	halfSpan := 0.5 / view.Zoom
	view.CenterX = clampFloat(view.CenterX, halfSpan, 1-halfSpan)
	view.CenterY = clampFloat(view.CenterY, halfSpan, 1-halfSpan)
	return view, nil
}

func (v *Volume) render(view viewport) *image.NRGBA {
	switch view.Mode {
	case modeMIP:
		return v.renderMIP(view)
	case modeDepth:
		return v.renderDepth(view)
	default:
		return v.renderVolume(view)
	}
}

func (v *Volume) projectPoint(px, py int, view viewport) (float64, float64, bool) {
	u := view.CenterX + ((float64(px)+0.5)/float64(view.Size)-0.5)/view.Zoom
	w := view.CenterY + ((float64(py)+0.5)/float64(view.Size)-0.5)/view.Zoom
	if u < 0 || u >= 1 || w < 0 || w >= 1 {
		return 0, 0, false
	}
	return u*float64(v.Width) - 0.5, w*float64(v.Height) - 0.5, true
}

type rgb struct {
	r, g, b float64
}

func (c rgb) clamp() color.NRGBA {
	return color.NRGBA{
		R: uint8(clampFloat(c.r, 0, 1) * 255),
		G: uint8(clampFloat(c.g, 0, 1) * 255),
		B: uint8(clampFloat(c.b, 0, 1) * 255),
		A: 255,
	}
}

func mixRGB(a, b rgb, t float64) rgb {
	return rgb{
		r: mix(a.r, b.r, t),
		g: mix(a.g, b.g, t),
		b: mix(a.b, b.b, t),
	}
}

func background(u, w float64) rgb {
	dx, dy := u-0.5, w-0.5
	radius := math.Sqrt(dx*dx + dy*dy)
	glow := math.Max(0, 1-radius*1.55)
	return rgb{
		r: 0.012 + 0.012*glow,
		g: 0.024 + 0.032*glow,
		b: 0.029 + 0.039*glow,
	}
}

func (v *Volume) sampleProjection(values []uint8, x, y float64) float64 {
	x = clampFloat(x, 0, float64(v.Width-1))
	y = clampFloat(y, 0, float64(v.Height-1))
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, v.Width-1), min(y0+1, v.Height-1)
	fx, fy := x-float64(x0), y-float64(y0)
	a := float64(values[v.planeIndex(x0, y0)])
	b := float64(values[v.planeIndex(x1, y0)])
	c := float64(values[v.planeIndex(x0, y1)])
	d := float64(values[v.planeIndex(x1, y1)])
	return mix(mix(a, b, fx), mix(c, d, fx), fy) / 255
}

func (v *Volume) sampleDepth(x, y float64) (float64, float64) {
	x = clampFloat(x, 0, float64(v.Width-1))
	y = clampFloat(y, 0, float64(v.Height-1))
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, v.Width-1), min(y0+1, v.Height-1)
	fx, fy := x-float64(x0), y-float64(y0)
	a := float64(v.DepthMap[v.planeIndex(x0, y0)])
	b := float64(v.DepthMap[v.planeIndex(x1, y0)])
	c := float64(v.DepthMap[v.planeIndex(x0, y1)])
	d := float64(v.DepthMap[v.planeIndex(x1, y1)])
	sa := float64(v.Strength[v.planeIndex(x0, y0)]) / 255
	sb := float64(v.Strength[v.planeIndex(x1, y0)]) / 255
	sc := float64(v.Strength[v.planeIndex(x0, y1)]) / 255
	sd := float64(v.Strength[v.planeIndex(x1, y1)]) / 255
	return mix(mix(a, b, fx), mix(c, d, fx), fy), mix(mix(sa, sb, fx), mix(sc, sd, fx), fy)
}

func (v *Volume) renderMIP(view viewport) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, view.Size, view.Size))
	for py := 0; py < view.Size; py++ {
		for px := 0; px < view.Size; px++ {
			u := view.CenterX + ((float64(px)+0.5)/float64(view.Size)-0.5)/view.Zoom
			w := view.CenterY + ((float64(py)+0.5)/float64(view.Size)-0.5)/view.Zoom
			base := background(u, w)
			x, y, inside := v.projectPoint(px, py, view)
			if !inside {
				img.SetNRGBA(px, py, base.clamp())
				continue
			}
			fiber := v.sampleProjection(v.MIPFiber, x, y)
			nuclei := v.sampleProjection(v.MIPNuclei, x, y)
			fiber = math.Pow(fiber, 0.86)
			nuclei = math.Pow(nuclei, 0.92)

			c := rgb{
				r: base.r + 0.36*fiber + 0.92*nuclei,
				g: base.g + 0.96*fiber + 0.36*nuclei,
				b: base.b + 0.76*fiber + 0.48*nuclei,
			}
			core := math.Pow(fiber, 4) * 0.30
			c.r += core
			c.g += core
			c.b += core
			img.SetNRGBA(px, py, c.clamp())
		}
	}
	return img
}

func depthPalette(t float64) rgb {
	stops := []struct {
		at float64
		c  rgb
	}{
		{0.00, rgb{1.00, 0.37, 0.32}},
		{0.24, rgb{1.00, 0.69, 0.29}},
		{0.48, rgb{0.89, 0.88, 0.38}},
		{0.70, rgb{0.18, 0.81, 0.68}},
		{0.86, rgb{0.15, 0.66, 0.94}},
		{1.00, rgb{0.52, 0.37, 0.94}},
	}
	t = clampFloat(t, 0, 1)
	for i := 1; i < len(stops); i++ {
		if t <= stops[i].at {
			local := (t - stops[i-1].at) / (stops[i].at - stops[i-1].at)
			return mixRGB(stops[i-1].c, stops[i].c, local)
		}
	}
	return stops[len(stops)-1].c
}

func (v *Volume) renderDepth(view viewport) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, view.Size, view.Size))
	for py := 0; py < view.Size; py++ {
		for px := 0; px < view.Size; px++ {
			u := view.CenterX + ((float64(px)+0.5)/float64(view.Size)-0.5)/view.Zoom
			w := view.CenterY + ((float64(py)+0.5)/float64(view.Size)-0.5)/view.Zoom
			base := background(u, w)
			x, y, inside := v.projectPoint(px, py, view)
			if !inside {
				img.SetNRGBA(px, py, base.clamp())
				continue
			}
			depth, strength := v.sampleDepth(x, y)
			level := math.Pow(strength, 0.82)
			lit := math.Pow(strength, 2.7)
			tint := depthPalette(depth)
			c := rgb{
				r: base.r + tint.r*level*0.92 + lit*0.20,
				g: base.g + tint.g*level*0.91 + lit*0.20,
				b: base.b + tint.b*level*0.88 + lit*0.20,
			}
			img.SetNRGBA(px, py, c.clamp())
		}
	}
	return img
}

func (v *Volume) sampleChannel(values []uint8, x, y float64, z int) float64 {
	x = clampFloat(x, 0, float64(v.Width-1))
	y = clampFloat(y, 0, float64(v.Height-1))
	x0, y0 := int(x), int(y)
	x1, y1 := min(x0+1, v.Width-1), min(y0+1, v.Height-1)
	fx, fy := x-float64(x0), y-float64(y0)
	z = clampInt(z, 0, v.Depth-1)
	a := float64(values[v.index(x0, y0, z)])
	b := float64(values[v.index(x1, y0, z)])
	c := float64(values[v.index(x0, y1, z)])
	d := float64(values[v.index(x1, y1, z)])
	return mix(mix(a, b, fx), mix(c, d, fx), fy) / 255
}

func (v *Volume) fiberShade(x, y float64, z int) (float64, float64) {
	step := 0.85
	dx := v.sampleChannel(v.Fiber, x+step, y, z) - v.sampleChannel(v.Fiber, x-step, y, z)
	dy := v.sampleChannel(v.Fiber, x, y+step, z) - v.sampleChannel(v.Fiber, x, y-step, z)
	dz := v.sampleChannel(v.Fiber, x, y, z+1) - v.sampleChannel(v.Fiber, x, y, z-1)
	gradient := hypot3(dx, dy, dz*1.35)
	if gradient < 1e-5 {
		return 0.72, 0
	}
	nx, ny, nz := -dx/gradient, -dy/gradient, -dz*1.35/gradient
	light := [3]float64{-0.48, -0.58, 0.66}
	lightLength := hypot3(light[0], light[1], light[2])
	diffuse := math.Abs(nx*light[0]+ny*light[1]+nz*light[2]) / lightLength
	shade := 0.40 + 0.70*diffuse + 0.16*math.Min(gradient*1.8, 1)
	return shade, math.Min(gradient*0.9, 1)
}

func (v *Volume) renderVolume(view viewport) *image.NRGBA {
	img := image.NewNRGBA(image.Rect(0, 0, view.Size, view.Size))
	fiberNear := rgb{0.50, 1.00, 0.80}
	fiberFar := rgb{0.14, 0.49, 1.00}
	nucleusNear := rgb{1.00, 0.52, 0.48}
	nucleusFar := rgb{0.65, 0.38, 1.00}

	for py := 0; py < view.Size; py++ {
		for px := 0; px < view.Size; px++ {
			u := view.CenterX + ((float64(px)+0.5)/float64(view.Size)-0.5)/view.Zoom
			w := view.CenterY + ((float64(py)+0.5)/float64(view.Size)-0.5)/view.Zoom
			base := background(u, w)
			x, y, inside := v.projectPoint(px, py, view)
			if !inside {
				img.SetNRGBA(px, py, base.clamp())
				continue
			}

			transmittance := 1.0
			out := rgb{}
			for z := 0; z < v.Depth; z++ {
				fiber := v.sampleChannel(v.Fiber, x, y, z)
				nuclei := v.sampleChannel(v.Nuclei, x, y, z)
				if fiber+nuclei < 0.015 {
					continue
				}
				shade, edge := v.fiberShade(x, y, z)
				shade = 0.72 + (shade-0.72)*0.65
				alpha := 0.300*math.Pow(fiber, 2.00) + 0.150*math.Pow(nuclei, 1.80)
				alpha *= 0.78 + 0.42*shade
				alpha = math.Min(alpha, 0.42)
				if alpha < 0.0015 {
					continue
				}

				depthT := float64(z) / float64(v.Depth-1)
				fiberColor := mixRGB(fiberNear, fiberFar, depthT*0.78)
				nucleusColor := mixRGB(nucleusNear, nucleusFar, depthT*0.72)
				localColor := rgb{
					r: (fiberColor.r*fiber + nucleusColor.r*nuclei*0.82) / math.Max(fiber+nuclei*0.82, 1e-5),
					g: (fiberColor.g*fiber + nucleusColor.g*nuclei*0.82) / math.Max(fiber+nuclei*0.82, 1e-5),
					b: (fiberColor.b*fiber + nucleusColor.b*nuclei*0.82) / math.Max(fiber+nuclei*0.82, 1e-5),
				}
				depthFade := 1 - 0.40*depthT
				alpha *= depthFade
				specular := math.Pow(fiber, 5) * edge * 0.62
				emission := 0.62 + 0.58*shade
				weight := transmittance * alpha
				out.r += weight * (localColor.r*emission + specular)
				out.g += weight * (localColor.g*emission + specular)
				out.b += weight * (localColor.b*emission + specular)
				transmittance *= 1 - alpha
				if transmittance < 0.018 {
					break
				}
			}
			c := rgb{
				r: out.r + base.r*transmittance,
				g: out.g + base.g*transmittance,
				b: out.b + base.b*transmittance,
			}
			img.SetNRGBA(px, py, c.clamp())
		}
	}
	return img
}
