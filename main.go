package main

import (
	"flag"
	"fmt"
	"math"
)

func main() {
	out := flag.String("o", "artifacts/fea_triptych.png", "output PNG path")
	nx := flag.Int("nx", 120, "elements along beam length")
	ny := flag.Int("ny", 24, "elements along beam height")
	scale := flag.Float64("scale", 0, "deformation magnification (0 = auto)")
	flag.Parse()

	const (
		L  = 200.0    // mm
		H  = 30.0     // mm
		T  = 10.0     // mm
		E  = 210000.0 // MPa
		NU = 0.3
		P  = 2000.0 // N
	)

	mesh := beamMesh(L, H, *nx, *ny, P)
	res := solve(mesh, E, NU, T)

	mag := *scale
	if mag <= 0 {
		mag = 0.08 * L / res.MaxDisp // auto: max displacement reads as 8% of length
	}

	vmin, vmax := math.Inf(1), math.Inf(-1)
	for _, v := range res.NodalVM {
		vmin = math.Min(vmin, v)
		vmax = math.Max(vmax, v)
	}
	fmt.Printf("nodes=%d elems=%d maxDisp=%.4f mm mag=x%.1f vm=[%.2f, %.2f] MPa\n",
		len(mesh.Nodes), len(mesh.Elems), res.MaxDisp, mag, vmin, vmax)

	if err := renderTriptych(*out, mesh, res, mag, vmin, vmax); err != nil {
		fmt.Println("render:", err)
	}
}
