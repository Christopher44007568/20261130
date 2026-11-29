package main

import (
	"fmt"
	"image/gif"
	"image/png"
	"os"
	"path/filepath"

	"museum-scene/museum"
)

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fail(err)
	}

	layers := museum.BuildLayers()

	// 三张独立层图（带 alpha）。
	writeLayerPNG(filepath.Join(outDir, "layer_background.png"), layers[0].Img)
	writeLayerPNG(filepath.Join(outDir, "layer_middle.png"), layers[1].Img)
	writeLayerPNG(filepath.Join(outDir, "layer_foreground.png"), layers[2].Img)

	// 三个焦平面的完整构图（不透明）。
	focus := []struct {
		name string
		z    float64
	}{
		{"composition_focus_background.png", museum.DepthBackground},
		{"composition_focus_middle.png", museum.DepthMiddle},
		{"composition_focus_foreground.png", museum.DepthForeground},
	}
	for _, f := range focus {
		frame := museum.Composite(layers, museum.Camera{X: 0}, f.z)
		writeOpaquePNG(filepath.Join(outDir, f.name), frame)
	}

	// 分层拆解图。
	writeOpaquePNG(filepath.Join(outDir, "layer_breakdown.png"), museum.BuildBreakdown(layers))

	// 视差 GIF 与静态联系表。
	positions := museum.CameraSweep(24, 5)
	g := museum.RenderFrames(layers, museum.DepthMiddle, positions, 480, 300)
	writeGIF(filepath.Join(outDir, "parallax_preview.gif"), g)
	strip := museum.BuildParallaxStrip(layers, museum.DepthMiddle,
		[]float64{positions[0], positions[6], positions[12], positions[18]}, 232, 145)
	writeOpaquePNG(filepath.Join(outDir, "parallax_strip.png"), strip)

	report := museum.SelfCheck(layers, positions)
	if err := os.WriteFile(filepath.Join(outDir, "selfcheck.txt"),
		[]byte(report), 0o644); err != nil {
		fail(err)
	}
	fmt.Print(report)
}

func writeLayerPNG(path string, im *museum.Image) {
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := png.Encode(f, museum.ToNRGBA(im)); err != nil {
		fail(err)
	}
}

func writeOpaquePNG(path string, im *museum.Image) {
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := png.Encode(f, museum.ToOpaqueNRGBA(im, museum.WallDark())); err != nil {
		fail(err)
	}
}

func writeGIF(path string, g *gif.GIF) {
	f, err := os.Create(path)
	if err != nil {
		fail(err)
	}
	defer f.Close()
	if err := gif.EncodeAll(f, g); err != nil {
		fail(err)
	}
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
