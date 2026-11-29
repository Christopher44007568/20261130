package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

var (
	bgColor     = RGB{0.94, 0.93, 0.90}
	groundColor = RGB{0.62, 0.66, 0.58}
	shadowColor = RGB{0.38, 0.40, 0.36}
)

// renderScene renders kept+cap triangles with ground and shadows into an
// anti-aliased (2x supersampled) image.
func renderScene(cam Camera, sec SectionResult, w, h int, shadows bool) *image.RGBA {
	cam.W, cam.H = w*2, h*2
	cam.Scale *= 2
	tris := groundQuad(groundColor, 26)
	if shadows {
		tris = append(tris, projectShadow(sec.Kept, shadowColor)...)
	}
	tris = append(tris, sec.Kept...)
	tris = append(tris, sec.Caps...)
	hi := Render(cam, tris, bgColor)
	return downsample(hi, w, h)
}

func downsample(src *image.RGBA, w, h int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var r, g, b int
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					c := src.RGBAAt(x*2+dx, y*2+dy)
					r += int(c.R)
					g += int(c.G)
					b += int(c.B)
				}
			}
			dst.SetRGBA(x, y, color.RGBA{uint8(r / 4), uint8(g / 4), uint8(b / 4), 255})
		}
	}
	return dst
}

func savePNG(img *image.RGBA, path string) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %s", path)
}

// sectionCam aims at target from the removed side of the cut, with a
// slight downward tilt so the ground and shadows stay visible.
func sectionCam(target Vec3, dist, scale float64) Camera {
	tilt := 10 * math.Pi / 180
	view := Vec3{0, math.Cos(tilt), -math.Sin(tilt)}
	return Camera{
		Origin: target.Sub(view.Scale(dist)),
		Right:  Vec3{1, 0, 0},
		Up:     Vec3{0, math.Sin(tilt), math.Cos(tilt)},
		Scale:  scale,
	}
}

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	solids := buildModel()
	log.Printf("model: %d solids", len(solids))

	// 1. full section through the building midline, kept side = back half
	full := Section(solids, Plane{P: Vec3{0, 4.0, 0}, N: Vec3{0, 1, 0}})
	log.Printf("full section: %d kept tris, %d cap tris", len(full.Kept), len(full.Caps))
	img := renderScene(sectionCam(Vec3{6, 4.0, 4.4}, 30, 60), full, 1280, 900, true)
	savePNG(img, filepath.Join(outDir, "section_full.png"))

	// 2. local section through the stairwell flight
	stair := Section(solids, Plane{P: Vec3{0, 5.5, 0}, N: Vec3{0, 1, 0}})
	log.Printf("stair section: %d kept tris, %d cap tris", len(stair.Kept), len(stair.Caps))
	img = renderScene(sectionCam(Vec3{10.0, 5.5, 4.5}, 30, 88), stair, 1100, 900, true)
	savePNG(img, filepath.Join(outDir, "section_stair.png"))

	// 3. plan projection: horizontal cut at 1.4 m, viewed from above
	plan := Section(solids, Plane{P: Vec3{0, 0, 1.4}, N: Vec3{0, 0, -1}})
	log.Printf("plan: %d kept tris, %d cap tris", len(plan.Kept), len(plan.Caps))
	cam := Camera{
		Origin: Vec3{6, 4, 40},
		Right:  Vec3{1, 0, 0},
		Up:     Vec3{0, 1, 0},
		Scale:  64,
	}
	img = renderScene(cam, plan, 1100, 900, false)
	savePNG(img, filepath.Join(outDir, "plan_projection.png"))
}
