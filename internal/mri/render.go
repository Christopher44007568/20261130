package mri

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

type Manifest struct {
	Version     int         `json:"version"`
	Title       string      `json:"title"`
	SourceLabel string      `json:"sourceLabel"`
	Synthetic   bool        `json:"synthetic"`
	Width       int         `json:"width"`
	Height      int         `json:"height"`
	SliceCount  int         `json:"sliceCount"`
	SpacingMM   float64     `json:"spacingMm"`
	StartZMM    float64     `json:"startZMm"`
	EndZMM      float64     `json:"endZMm"`
	Window      Window      `json:"window"`
	ErrorScale  float64     `json:"errorScale"`
	MeanError   float64     `json:"meanError"`
	MaxError    float64     `json:"maxError"`
	Stats       SeriesStats `json:"stats"`
	Slices      []SliceView `json:"slices"`
}

type SeriesStats struct {
	GainMin       float64 `json:"gainMin"`
	GainMax       float64 `json:"gainMax"`
	SourceHighMin float64 `json:"sourceHighMin"`
	SourceHighMax float64 `json:"sourceHighMax"`
}

type SliceView struct {
	Number       int           `json:"number"`
	PositionMM   float64       `json:"positionMm"`
	OriginalURL  string        `json:"originalUrl"`
	CorrectedURL string        `json:"correctedUrl"`
	ErrorURL     string        `json:"errorUrl"`
	ThumbnailURL string        `json:"thumbnailUrl"`
	Exposure     SliceEstimate `json:"exposure"`
	MeanError    float64       `json:"meanError"`
	MaxError     float64       `json:"maxError"`
}

func BuildManifest(p *ProcessedSeries, baseURL string) Manifest {
	m := Manifest{
		Version:     1,
		Title:       p.Source.Title,
		SourceLabel: p.Source.SourceLabel,
		Synthetic:   p.Source.Synthetic,
		Width:       p.Source.Width,
		Height:      p.Source.Height,
		SliceCount:  len(p.Source.Slices),
		SpacingMM:   p.Source.SpacingMM,
		StartZMM:    p.Source.Slices[0].PositionMM,
		EndZMM:      p.Source.Slices[len(p.Source.Slices)-1].PositionMM,
		Window:      p.Window,
		ErrorScale:  p.ErrorScale,
		MeanError:   p.MeanError,
		MaxError:    p.MaxError,
	}
	if len(p.Estimates) > 0 {
		m.Stats.GainMin = p.Estimates[0].Gain
		m.Stats.GainMax = p.Estimates[0].Gain
		m.Stats.SourceHighMin = p.Estimates[0].SourceHigh
		m.Stats.SourceHighMax = p.Estimates[0].SourceHigh
	}
	for i, sl := range p.Source.Slices {
		est := p.Estimates[i]
		meanErr, maxErr := 0.0, 0.0
		for _, v := range p.Errors[i].Pixels {
			meanErr += v
			if v > maxErr {
				maxErr = v
			}
		}
		if len(p.Errors[i].Pixels) > 0 {
			meanErr /= float64(len(p.Errors[i].Pixels))
		}
		m.Stats.GainMin = math.Min(m.Stats.GainMin, est.Gain)
		m.Stats.GainMax = math.Max(m.Stats.GainMax, est.Gain)
		m.Stats.SourceHighMin = math.Min(m.Stats.SourceHighMin, est.SourceHigh)
		m.Stats.SourceHighMax = math.Max(m.Stats.SourceHighMax, est.SourceHigh)
		stem := fmt.Sprintf("slice_%03d", sl.Number)
		m.Slices = append(m.Slices, SliceView{
			Number:       sl.Number,
			PositionMM:   sl.PositionMM,
			OriginalURL:  joinURL(baseURL, stem+"_original.png"),
			CorrectedURL: joinURL(baseURL, stem+"_corrected.png"),
			ErrorURL:     joinURL(baseURL, stem+"_error.png"),
			ThumbnailURL: joinURL(baseURL, stem+"_thumb.png"),
			Exposure:     est,
			MeanError:    meanErr,
			MaxError:     maxErr,
		})
	}
	return m
}

func joinURL(base, name string) string {
	if base == "" {
		return name
	}
	return string(filepath.ToSlash(filepath.Join(base, name)))
}

// WriteOutput writes all source thumbnails, corrected slices, correction error
// maps and a manifest. The caller can serve the directory as static files.
func WriteOutput(p *ProcessedSeries, dir string) (Manifest, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return Manifest{}, err
	}
	manifest := BuildManifest(p, "data")
	for i, sl := range p.Source.Slices {
		stem := fmt.Sprintf("slice_%03d", sl.Number)
		if err := writeGrayPNG(filepath.Join(dir, stem+"_original.png"),
			renderOriginal(sl.Pixels, sl.Width, sl.Height)); err != nil {
			return Manifest{}, err
		}
		if err := writeGrayPNG(filepath.Join(dir, stem+"_corrected.png"),
			renderCorrected(p, p.Corrected[i].Pixels, sl.Width, sl.Height)); err != nil {
			return Manifest{}, err
		}
		if err := writeRGBApng(filepath.Join(dir, stem+"_error.png"),
			renderError(p.Errors[i].Pixels, p.ErrorScale, sl.Width, sl.Height)); err != nil {
			return Manifest{}, err
		}
		if err := writeGrayPNG(filepath.Join(dir, stem+"_thumb.png"),
			resizeGray(renderOriginal(sl.Pixels, sl.Width, sl.Height), 112, 112)); err != nil {
			return Manifest{}, err
		}
	}
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return Manifest{}, err
	}
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), data, 0o644); err != nil {
		return Manifest{}, err
	}
	return manifest, nil
}

func RenderCorrectedPNG(p *ProcessedSeries, frame Frame) ([]byte, error) {
	img := renderCorrected(p, frame.Corrected, frame.Width, frame.Height)
	return encodePNG(img)
}

func RenderErrorPNG(p *ProcessedSeries, frame Frame) ([]byte, error) {
	img := renderError(frame.Error, p.ErrorScale, frame.Width, frame.Height)
	return encodePNG(img)
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func renderOriginal(pixels []float64, w, h int) *image.Gray {
	out := image.NewGray(image.Rect(0, 0, w, h))
	for i, v := range pixels {
		v = math.Pow(clamp01(v), 0.92)
		out.Pix[i] = uint8(math.Round(v * 255))
	}
	return out
}

func renderCorrected(p *ProcessedSeries, pixels []float64, w, h int) *image.Gray {
	out := image.NewGray(image.Rect(0, 0, w, h))
	for i, v := range pixels {
		out.Pix[i] = uint8(math.Round(p.Window.Apply(v) * 255))
	}
	return out
}

func renderError(pixels []float64, scale float64, w, h int) *image.RGBA {
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	if scale <= 0 {
		scale = 1
	}
	for i, v := range pixels {
		t := clamp01(v / scale)
		c := errorColor(t)
		out.SetRGBA(i%w, i/w, c)
	}
	return out
}

func errorColor(t float64) color.RGBA {
	// Perceptually separated heat ramp: transparent-black -> indigo -> red ->
	// amber -> warm white. Strong correction residuals are easy to spot.
	stops := [...]struct {
		pos float64
		c   [3]float64
	}{
		{0.00, [3]float64{4, 5, 16}},
		{0.18, [3]float64{35, 24, 92}},
		{0.42, [3]float64{145, 30, 100}},
		{0.68, [3]float64{239, 77, 45}},
		{0.86, [3]float64{255, 190, 52}},
		{1.00, [3]float64{255, 249, 220}},
	}
	for i := 0; i < len(stops)-1; i++ {
		if t <= stops[i+1].pos {
			a := stops[i]
			b := stops[i+1]
			f := (t - a.pos) / (b.pos - a.pos)
			return color.RGBA{
				R: uint8(math.Round(a.c[0]*(1-f) + b.c[0]*f)),
				G: uint8(math.Round(a.c[1]*(1-f) + b.c[1]*f)),
				B: uint8(math.Round(a.c[2]*(1-f) + b.c[2]*f)),
				A: 255,
			}
		}
	}
	return color.RGBA{255, 249, 220, 255}
}

func resizeGray(src *image.Gray, w, h int) *image.Gray {
	out := image.NewGray(image.Rect(0, 0, w, h))
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < h; y++ {
		sy := float64(y) * float64(sh-1) / float64(maxInt(h-1, 1))
		y0 := int(math.Floor(sy))
		y1 := minInt(y0+1, sh-1)
		fy := sy - float64(y0)
		for x := 0; x < w; x++ {
			sx := float64(x) * float64(sw-1) / float64(maxInt(w-1, 1))
			x0 := int(math.Floor(sx))
			x1 := minInt(x0+1, sw-1)
			fx := sx - float64(x0)
			v00 := float64(src.GrayAt(x0, y0).Y)
			v10 := float64(src.GrayAt(x1, y0).Y)
			v01 := float64(src.GrayAt(x0, y1).Y)
			v11 := float64(src.GrayAt(x1, y1).Y)
			top := v00*(1-fx) + v10*fx
			bottom := v01*(1-fx) + v11*fx
			out.SetGray(x, y, color.Gray{Y: uint8(math.Round(top*(1-fy) + bottom*fy))})
		}
	}
	return out
}

func writeGrayPNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

func writeRGBApng(path string, img image.Image) error {
	return writeGrayPNG(path, img)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
