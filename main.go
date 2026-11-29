package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"
)

type viewConfig struct {
	name        string
	eye, target Vec3
	fov         float64
	hideCeiling bool
	indirect    bool
	lightScale  float64
	gain        float64
	radius      int
	strength    float64
}

func main() {
	spp := flag.Int("spp", 48, "每像素采样数")
	width := flag.Int("w", 560, "输出宽度（像素）")
	height := flag.Int("h", 380, "输出高度（像素）")
	outDir := flag.String("out", "artifacts", "PNG 输出目录")
	flag.Parse()

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fatal(err)
	}
	aspect := float64(*width) / float64(*height)
	views := []viewConfig{
		{
			name: "front", eye: Vec3{0, 1.95, 3.05}, target: Vec3{0, 2.25, -2.4},
			fov: math.Pi / 3.1, lightScale: 1, gain: 1.0, radius: 26, strength: 0.42,
		},
		{
			name: "top", eye: Vec3{0, 9.5, 0.25}, target: Vec3{0, 0, 0.0},
			fov: math.Pi / 2.2, hideCeiling: true, lightScale: 0.03, gain: 1.7, radius: 22, strength: 0.5,
		},
		{
			name: "indirect", eye: Vec3{0, 1.95, 3.05}, target: Vec3{0, 2.25, -2.4},
			fov: math.Pi / 3.1, indirect: true, lightScale: 1, gain: 1.0, radius: 30, strength: 0.55,
		},
	}

	for _, v := range views {
		start := time.Now()
		scene := BuildScene(v.hideCeiling, v.lightScale)
		cam := NewCamera(v.eye, v.target, v.fov, aspect)
		frame := Render(scene, cam, *width, *height, *spp)
		frame = denoiseFrame(frame, 1.0, 0.18)
		pixels := localExposure(frame, v.indirect, v.radius, v.strength, v.gain)
		path := filepath.Join(*outDir, v.name+".png")
		if err := writePNG(path, *width, *height, pixels); err != nil {
			fatal(err)
		}
		directE, indirectE := energyStats(frame)
		fmt.Printf("%-9s -> %s  (%v)  直接光=%.3f 间接光=%.3f 间接占比=%.1f%%\n",
			v.name, path, time.Since(start).Round(time.Millisecond),
			directE, indirectE, 100*indirectE/(directE+indirectE+1e-9))
	}
}

// energyStats 统计全图平均直接/间接亮度，用于验证反弹光确实存在。
func energyStats(f *Frame) (float64, float64) {
	d, ind := 0.0, 0.0
	for i := range f.direct {
		d += f.direct[i].Luminance()
		ind += f.indirect[i].Luminance()
	}
	n := float64(len(f.direct))
	return d / n, ind / n
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
