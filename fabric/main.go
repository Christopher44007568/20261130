package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

// report is the machine-readable verification of every requirement.
type report struct {
	FragmentSize     int         `json:"fragmentSize"`
	ZoomSize         int         `json:"zoomSize"`
	ModelPitchPx     float64     `json:"modelPitchPx"`
	WeaveFaded       weaveReport `json:"weaveFaded"`
	WeaveRestored    weaveReport `json:"weaveRestored"`
	DensityChanged   bool        `json:"densityChanged"`
	Color            colorReport `json:"color"`
	DamagePixels     int         `json:"damagePixels"`
	MaskRedPixels    int         `json:"maskRedPixels"`
	HoleCount        int         `json:"holeCount"`
	CrackCount       int         `json:"crackCount"`
	EdgeWearCount    int         `json:"edgeWearCount"`
	DefectPixelsKept int         `json:"defectPixelsKept"`
	Outputs          []string    `json:"outputs"`
}

func main() {
	outDir := flag.String("out", "artifacts/output", "directory for rendered PNGs and report")
	seed := flag.Uint64("seed", 20261130, "deterministic generator seed")
	pitch := flag.Float64("pitch", 12, "yarn pitch in source pixels")
	flag.Parse()

	if err := run(*outDir, *seed, *pitch); err != nil {
		fmt.Fprintln(os.Stderr, "fabric:", err)
		os.Exit(1)
	}
}

func run(outDir string, seed uint64, pitch float64) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	r := newRNG(seed)
	model := newFabricModel(pitch, r)
	damage := buildDamage(r)
	rd := &renderer{model: model, damage: damage, rng: r}

	// 1. Observed fragment: faded residual colour with intact weave direction.
	faded := rd.renderFaded()
	// 2. Damage mask derived from the same defect classification.
	mask := rd.renderMask(faded)
	// 3. Residual colour extraction and inferred original dye.
	colorRep := residualColors(faded, rd)
	// 4. Restoration: recolour intact yarn only, density and defects untouched.
	restored := rd.renderFragment(true, colorRep)
	// 5. Four-times local magnification preserving pixel blocks and fibres.
	zoom := renderZoom(faded)
	// 6. Contact sheet presenting all views together.
	sheet := buildContactSheet(faded, mask, restored, zoom)

	fadedRep := analyzeWeave(faded)
	restoredRep := analyzeWeave(restored)
	rep := report{
		FragmentSize:   fragmentSize,
		ZoomSize:       zoomSize,
		ModelPitchPx:   pitch,
		WeaveFaded:     fadedRep,
		WeaveRestored:  restoredRep,
		DensityChanged: densityChanged(fadedRep, restoredRep),
		Color:          colorRep,
		HoleCount:      len(damage.holes),
		CrackCount:     len(damage.cracks),
		EdgeWearCount:  len(damage.wear),
	}
	rep.DamagePixels, rep.MaskRedPixels = countDamage(rd, mask)
	rep.DefectPixelsKept = countKeptDefects(rd, faded, restored)

	files := map[string]*os.File{}
	paths := []string{
		"original.png", "damage_mask.png", "reconstructed.png",
		"zoom.png", "contact_sheet.png",
	}
	for _, name := range paths {
		f, err := os.Create(filepath.Join(outDir, name))
		if err != nil {
			return err
		}
		files[name] = f
	}
	enc := png.Encoder{CompressionLevel: png.DefaultCompression}
	views := map[string]image.Image{
		"original.png":      faded,
		"damage_mask.png":   mask,
		"reconstructed.png": restored,
		"zoom.png":          zoom,
		"contact_sheet.png": sheet,
	}
	for name, img := range views {
		if err := enc.Encode(files[name], img); err != nil {
			return err
		}
	}
	for _, f := range files {
		f.Close()
	}

	rep.Outputs = append(rep.Outputs, paths...)
	rep.Outputs = append(rep.Outputs, "report.json")
	jf, err := os.Create(filepath.Join(outDir, "report.json"))
	if err != nil {
		return err
	}
	defer jf.Close()
	enc2 := json.NewEncoder(jf)
	enc2.SetIndent("", "  ")
	if err := enc2.Encode(rep); err != nil {
		return err
	}
	fmt.Printf("rendered %d views into %s\n", len(paths), outDir)
	fmt.Printf("weave pitch %.2fpx, density changed after repair: %v\n",
		pitch, rep.DensityChanged)
	return nil
}
