// Command colorgrade runs the standard-library-only color grading pipeline:
// color-card probing, skin/exposure statistics, guarded white balance and
// three-view rendering (raw, corrected, error heatmap).
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"colorgrade/internal/chart"
	"colorgrade/internal/pipeline"
	"colorgrade/internal/render"
	"colorgrade/internal/wb"
)

type report struct {
	Input        string            `json:"input"`
	Card         cardReport        `json:"card"`
	WhiteBalance wbReport          `json:"whiteBalance"`
	ProductGuard guardReport       `json:"productGuard"`
	Skin         skinReport        `json:"skin"`
	Exposure     exposureReport    `json:"exposure"`
	ErrorHeatmap heatmapReport     `json:"errorHeatmap"`
	Outputs      map[string]string `json:"outputs"`
}

type cardReport struct {
	Detected     bool          `json:"detected"`
	Frame        [4]int        `json:"frame"`
	Grid         [4]int        `json:"grid"`
	Confidence   float64       `json:"confidence"`
	Patches      []patchReport `json:"patches"`
	SkippedCount int           `json:"skippedCount"`
	NeutralUsed  int           `json:"neutralPatchesUsed"`
}

type patchReport struct {
	Row           int     `json:"row"`
	Col           int     `json:"col"`
	Status        string  `json:"status"`
	MedianRGB     [3]int  `json:"medianRGB"`
	DarkFraction  float64 `json:"darkFraction"`
	GlareFraction float64 `json:"glareFraction"`
	DeltaE        float64 `json:"deltaE,omitempty"`
}

type wbReport struct {
	GainsEstimated [3]float64 `json:"gainsEstimated"`
	GainsApplied   [3]float64 `json:"gainsApplied"`
	LimitMin       float64    `json:"limitMin"`
	LimitMax       float64    `json:"limitMax"`
}

type guardReport struct {
	Alpha             float64 `json:"alpha"`
	MinSaturationKeep float64 `json:"minSaturationRetention"`
}

type skinReport struct {
	PixelCount int        `json:"pixelCount"`
	BBox       [4]int     `json:"bbox"`
	MeanRGB    [3]int     `json:"meanRGB"`
	MeanLab    [3]float64 `json:"meanLab"`
}

type exposureReport struct {
	HighlightPct float64 `json:"highlightClipPct"`
	ShadowPct    float64 `json:"shadowClipPct"`
	MeanLuma     float64 `json:"meanLuma"`
}

type heatmapReport struct {
	MeanDeltaE float64 `json:"meanDeltaE"`
	MaxDeltaE  float64 `json:"maxDeltaE"`
}

func main() {
	input := flag.String("in", "artifacts/raw_scene.png", "input frame (PNG/JPEG)")
	outDir := flag.String("out", "out", "output directory")
	minKeep := flag.Float64("min-sat-keep", 0.90,
		"minimum vivid-color saturation retention after white balance")
	flag.Parse()

	if err := run(*input, *outDir, *minKeep); err != nil {
		fmt.Fprintln(os.Stderr, "colorgrade:", err)
		os.Exit(1)
	}
}

func run(input, outDir string, minKeep float64) error {
	src, err := loadFrame(input)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	det := chart.Detect(src)
	fullGains, neutralUsed := wb.Estimate(det, wb.DefaultLimits)
	applied, alpha := wb.Protect(src, fullGains, minKeep)
	corrected := pipeline.Apply(src, applied)

	skinMask, skin := pipeline.SkinRegion(src, det)
	_ = skinMask
	rawExp, rawClass := pipeline.Exposure(src, det)
	corrExp, corrClass := pipeline.Exposure(corrected, det)
	meanDE, maxDE := pipeline.PatchErrors(corrected, det)

	rawView := render.AnnotatedRaw(src, det, skin, rawExp, rawClass)
	corrView := render.CorrectedView(corrected, det, skin, corrExp, corrClass,
		alpha, applied.R, applied.G, applied.B)
	heatView := render.Heatmap(src.Bounds(), det)

	paths := map[string]string{
		"raw":       filepath.Join(outDir, "raw_annotated.png"),
		"corrected": filepath.Join(outDir, "corrected_preview.png"),
		"heatmap":   filepath.Join(outDir, "error_heatmap.png"),
	}
	if err := writePNG(paths["raw"], rawView); err != nil {
		return err
	}
	if err := writePNG(paths["corrected"], corrView); err != nil {
		return err
	}
	if err := writePNG(paths["heatmap"], heatView); err != nil {
		return err
	}

	rep := buildReport(input, det, fullGains, applied, alpha, minKeep,
		skin, rawExp, meanDE, maxDE, neutralUsed, paths)
	return writeJSON(filepath.Join(outDir, "report.json"), rep)
}

func buildReport(input string, det *chart.Detection, full, applied wb.Gains,
	alpha, minKeep float64, skin pipeline.SkinStats,
	exp pipeline.ExposureStats, meanDE, maxDE float64,
	neutralUsed int, paths map[string]string) report {
	rep := report{
		Input: input,
		Card: cardReport{
			Detected:    det.Confidence > 0,
			Frame:       [4]int{det.Frame.X0, det.Frame.Y0, det.Frame.X1, det.Frame.Y1},
			Grid:        [4]int{det.Grid.X0, det.Grid.Y0, det.Grid.X1, det.Grid.Y1},
			Confidence:  det.Confidence,
			NeutralUsed: neutralUsed,
		},
		WhiteBalance: wbReport{
			GainsEstimated: [3]float64{full.R, full.G, full.B},
			GainsApplied:   [3]float64{applied.R, applied.G, applied.B},
			LimitMin:       wb.DefaultLimits.Min,
			LimitMax:       wb.DefaultLimits.Max,
		},
		ProductGuard: guardReport{Alpha: alpha, MinSaturationKeep: minKeep},
		Skin: skinReport{
			PixelCount: skin.Count,
			BBox:       [4]int{skin.BBox.X0, skin.BBox.Y0, skin.BBox.X1, skin.BBox.Y1},
			MeanRGB:    [3]int{int(skin.MeanRGB.R), int(skin.MeanRGB.G), int(skin.MeanRGB.B)},
			MeanLab:    [3]float64{skin.MeanLab.L, skin.MeanLab.A, skin.MeanLab.B},
		},
		Exposure: exposureReport{
			HighlightPct: exp.HighlightPct,
			ShadowPct:    exp.ShadowPct,
			MeanLuma:     exp.MeanLuma,
		},
		ErrorHeatmap: heatmapReport{MeanDeltaE: meanDE, MaxDeltaE: maxDE},
		Outputs:      paths,
	}
	for i := range det.Patches {
		p := &det.Patches[i]
		rep.Card.Patches = append(rep.Card.Patches, patchReport{
			Row:           p.Row,
			Col:           p.Col,
			Status:        string(p.Status),
			MedianRGB:     [3]int{int(p.Median.R), int(p.Median.G), int(p.Median.B)},
			DarkFraction:  p.DarkFraction,
			GlareFraction: p.GlareFraction,
			DeltaE:        p.DeltaE,
		})
		if p.Status != chart.StatusOK {
			rep.Card.SkippedCount++
		}
	}
	return rep
}

func loadFrame(path string) (*image.NRGBA, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	return toNRGBA(img), nil
}

func toNRGBA(img image.Image) *image.NRGBA {
	if n, ok := img.(*image.NRGBA); ok {
		return n
	}
	out := image.NewNRGBA(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			i := out.PixOffset(x, y)
			r, g, b, _ := img.At(x, y).RGBA()
			out.Pix[i] = uint8(r >> 8)
			out.Pix[i+1] = uint8(g >> 8)
			out.Pix[i+2] = uint8(b >> 8)
			out.Pix[i+3] = 255
		}
	}
	return out
}

func writePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
