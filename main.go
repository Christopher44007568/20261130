package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
)

func main() {
	outDir := flag.String("out", "artifacts", "output directory")
	quality := flag.Int("ss", 2, "supersampling factor")
	flag.Parse()

	surface := NewWavySurface()
	layout := NewGridLayout(surface)
	scene := BuildScene(layout)
	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		log.Fatal(err)
	}

	views := []struct {
		name string
		cam  Camera
	}{
		{
			name: "01_front.png",
			cam: NewCamera(
				Vec3{X: 0, Y: 5.4, Z: 34},
				Vec3{X: 0, Y: 5.4, Z: 0},
				Vec3{Y: 1}, 22.5, 1280, 820,
			),
		},
		{
			name: "02_oblique.png",
			cam: NewCamera(
				Vec3{X: 19.5, Y: 9.1, Z: 27},
				Vec3{X: -0.2, Y: 5.15, Z: 0},
				Vec3{Y: 1}, 26, 1280, 820,
			),
		},
		{
			name: "03_node_detail.png",
			cam:  detailCamera(layout),
		},
	}

	for _, view := range views {
		img := Render(scene.Triangles, view.cam, *quality)
		if err := savePNG(filepath.Join(*outDir, view.name), img); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("rendered %s (%dx%d)\n", view.name, view.cam.Width, view.cam.Height)
	}
	if err := writeLayout(filepath.Join(*outDir, "grid.json"), layout); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("layout: %d columns x %d rows, surface arc %.2f m\n",
		layout.Columns, layout.Rows, surface.TotalArc())
}

func detailCamera(l *GridLayout) Camera {
	const column, row = 7, 3
	p := l.Node(column, row)
	normal := l.NodeNormal(column, row)
	tangent := l.Surface.TangentU(l.ULines[column], l.VLines[row])
	eye := p.Add(normal.Mul(2.10)).
		Add(tangent.Mul(0.58)).
		Add(Vec3{Y: 0.48})
	return NewCamera(eye, p.Add(Vec3{Y: 0.02}), Vec3{Y: 1}, 46, 1100, 880)
}

func savePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	encErr := png.Encode(f, img)
	closeErr := f.Close()
	if encErr != nil {
		return encErr
	}
	return closeErr
}
