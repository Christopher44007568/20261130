package main

import (
	"fmt"
	"image/png"
	"os"
)

func main() {
	mesh := buildScene()
	rng := newGaussian(20261130)

	// Radiometric camera looks along -Z at the equipment front faces.
	thermalCam := NewCamera(Vec3{0, 18, 72}, Vec3{0, 16, 0}, thermalF, thermalW, thermalH)

	// First pass establishes the true measured temperature range.
	probeScale := NewScale(AmbientC, 100)
	_, probe := renderThermal(thermalCam, mesh, probeScale, newGaussian(20261130))
	scale := NewScale(AmbientC, probe.MaxC)

	// Second pass renders the thermal image and surface map with the real scale.
	rawThermal, sm := renderThermal(thermalCam, mesh, scale, rng)

	thermalCanvas := composeThermal(rawThermal)
	drawColorBar(thermalCanvas, scale, "T / C")

	mappedCanvas := renderMapped(mesh, sm, scale, thermalCam)
	drawColorBar(mappedCanvas, scale, "T / C")

	vol := buildVolume(mesh, sm)
	sectionCanvas := renderSection(vol, scale)
	drawColorBar(sectionCanvas, scale, "T / C")

	out := map[string]*os.File{}
	files := []string{"thermal_original.png", "surface_mapped.png", "section.png"}
	for _, name := range files {
		f, err := os.Create(name)
		must(err)
		out[name] = f
	}
	must(png.Encode(out[files[0]], thermalCanvas))
	must(png.Encode(out[files[1]], mappedCanvas))
	must(png.Encode(out[files[2]], sectionCanvas))
	for _, f := range out {
		must(f.Close())
	}

	printValidation(mesh, sm, scale, vol, thermalCam)
}

func printValidation(mesh *Mesh, sm *SurfaceMap, sc Scale, vol *VoxelField, thermalCam Camera) {
	mappedVerts, totalVerts := 0, len(sm.Mapped)
	for _, m := range sm.Mapped {
		if m {
			mappedVerts++
		}
	}
	unmappedTris := 0
	backMappedTris := 0
	for ti := range mesh.Tris {
		base := ti * 3
		if !sm.Mapped[base] || !sm.Mapped[base+1] || !sm.Mapped[base+2] {
			unmappedTris++
		}
		// A face pointing away from the thermal camera must never carry
		// front-face heat; the ray caster can only hit front-facing walls.
		towardCam := thermalCam.Origin.Sub(mesh.Tris[ti].V[0]).Dot(mesh.Tris[ti].N)
		if towardCam < 0 && sm.Mapped[base] {
			backMappedTris++
		}
	}

	// Round-trip check: bar position -> temperature -> color -> bar position.
	lo := sc.Color(sc.MinC)
	hi := sc.Color(sc.MaxC)
	midT := (sc.MinC + sc.MaxC) / 2
	mid := sc.Color(midT)
	maxErr := 0.0
	for f := 0.0; f <= 1.0; f += 0.01 {
		back := sc.Norm(sc.Temperature(f))
		if d := back - f; d < 0 {
			d = -d
		} else if d > maxErr {
			maxErr = d
		}
	}

	solid, direct := 0, 0
	for i := range vol.Solid {
		if vol.Solid[i] {
			solid++
		}
		if vol.Measured[i] {
			direct++
		}
	}
	sliceSolid, sliceMeasured := vol.planeStats(3.0, sectionY)

	fmt.Println("thermal back-projection validation")
	fmt.Printf("  detector pixels        : %d x %d\n", thermalCam.W, thermalCam.H)
	fmt.Printf("  surface ray samples    : %d (%.1f%% of %d sub-pixel rays)\n",
		sm.HitPixels, 100*float64(sm.HitPixels)/float64(thermalCam.W*thermalCam.H*9),
		thermalCam.W*thermalCam.H*9)
	fmt.Printf("  back-face hits         : %d (must be 0; front occludes back)\n", sm.BackHits)
	fmt.Printf("  measured range         : %.2f C .. %.2f C\n", sm.MinC, sm.MaxC)
	fmt.Printf("  mapped vertices        : %d / %d (%.1f%%)\n", mappedVerts, totalVerts,
		100*float64(mappedVerts)/float64(totalVerts))
	fmt.Printf("  triangles kept gray    : %d / %d\n", unmappedTris, len(mesh.Tris))
	fmt.Printf("  back faces mapped      : %d (must be 0; back stays gray)\n", backMappedTris)
	fmt.Printf("  colorbar endpoints     : min rgb=(%d,%d,%d) max rgb=(%d,%d,%d)\n",
		lo.R, lo.G, lo.B, hi.R, hi.G, hi.B)
	fmt.Printf("  midpoint round trip    : %.2f C -> rgb=(%d,%d,%d)\n", midT, mid.R, mid.G, mid.B)
	fmt.Printf("  scale inverse max err  : %.2e (norm -> C -> norm)\n", maxErr)
	fmt.Printf("  volume voxels          : solid=%d direct-measured=%d extrapolated=%d\n",
		solid, direct, solid-direct)
	fmt.Printf("  horizontal cut Y=%.1f    : solid cells=%d measured-skin=%d interior=%d\n",
		sectionY, sliceSolid, sliceMeasured, sliceSolid-sliceMeasured)
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
