package main

import (
	"fmt"
	"log"
	"os"
)

// Composite places despilled foreground over background using alpha.
func Composite(fg, bg *FImage, alpha []float64) *FImage {
	out := NewFImage(fg.W, fg.H)
	for y := 0; y < fg.H; y++ {
		for x := 0; x < fg.W; x++ {
			a := alpha[y*fg.W+x]
			fr, fgG, fb := fg.At(x, y)
			br, bgG, bb := bg.At(x, y)
			out.Set(x, y,
				fr*a+br*(1-a),
				fgG*a+bgG*(1-a),
				fb*a+bb*(1-a),
			)
		}
	}
	return out
}

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		log.Fatal(err)
	}
	const W, H = 640, 480

	fmt.Println("generating green-screen plate...")
	plate := GenPlate(W, H)
	must(plate.SavePNG(outDir + "/01_original_greenscreen.png"))

	params := KeyParams{
		Screen:   estimateScreen(plate),
		Lo:       0.12,
		Hi:       0.88,
		ErodePx:  1,
		SpillK:   0.35,
		SpillMix: 1.0,
	}
	fmt.Printf("estimated screen color: %.3f %.3f %.3f\n",
		params.Screen[0], params.Screen[1], params.Screen[2])

	fmt.Println("keying (chroma key + edge shrink + spill suppression)...")
	fg, alpha := Key(plate, params)
	must(SaveGrayPNG(outDir+"/02_matte.png", W, H, alpha))
	must(fg.SavePNG(outDir + "/03_foreground_despilled.png"))

	fmt.Println("rendering 3D background...")
	bg := RenderBackground(W, H)
	must(bg.SavePNG(outDir + "/04_background.png"))

	fmt.Println("compositing...")
	comp := Composite(fg, bg, alpha)
	must(comp.SavePNG(outDir + "/05_composite.png"))

	fmt.Println("done. outputs in", outDir)
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
