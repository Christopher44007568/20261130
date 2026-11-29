package main

import (
	"fmt"
	"math"
	"math/rand"
	"os"
)

// verifyStepInvariance checks that the main-vortex passage point of a
// streamline does not move when the integration step size changes.
func verifyStepInvariance() {
	fmt.Println("== step-size invariance of the main vortex ==")
	// The ABC flow is chaotic, so trajectory errors amplify exponentially
	// with arc length. A moderate arc keeps the comparison a test of
	// integrator accuracy rather than of Lyapunov divergence.
	const arc = 12.0
	ref := NewIntegrator()
	ref.MaxArc = arc
	ref.Tol = 1e-9 // high-accuracy reference
	seeds := []Vec3{
		{1.0, 2.0, 3.0},
		{4.2, 1.1, 2.2},
		{2.5, 5.0, 1.0},
	}
	worst := 0.0
	for _, s := range seeds {
		want := ref.Integrate(s).VortexPassage()
		fmt.Printf("seed (%.1f, %.1f, %.1f): reference (%.6f, %.6f, %.6f)\n",
			s.X, s.Y, s.Z, want.X, want.Y, want.Z)
		adaptive := NewIntegrator()
		adaptive.MaxArc = arc // production tolerance 1e-7
		got := adaptive.Integrate(s).VortexPassage()
		dev := got.Sub(want).Norm()
		if dev > worst {
			worst = dev
		}
		fmt.Printf("  adaptive tol=1e-7 -> (%.6f, %.6f, %.6f)  dev=%.3e\n",
			got.X, got.Y, got.Z, dev)
		for _, h := range []float64{0.1, 0.05, 0.025} {
			got := IntegrateFixed(s, h, arc).VortexPassage()
			dev := got.Sub(want).Norm()
			if dev > worst {
				worst = dev
			}
			fmt.Printf("  fixed h=%.2f -> (%.6f, %.6f, %.6f)  dev=%.3e\n",
				h, got.X, got.Y, got.Z, dev)
		}
	}
	fmt.Printf("worst deviation: %.3e (domain size %.3f)\n\n", worst, domainMax)
	if worst > 1e-2 {
		fmt.Fprintln(os.Stderr, "WARNING: vortex position drifts with step size")
	}
}

func main() {
	verifyStepInvariance()

	if err := os.MkdirAll("out", 0o755); err != nil {
		panic(err)
	}
	rng := rand.New(rand.NewSource(20261130))

	const nSeeds = 140
	seeds, resampled := SeedPoints(nSeeds, rng)
	core3d := VortexCore(48, 0.7)
	ring := RingSeeds(core3d, 0.5, 32)
	seeds = append(seeds, ring...)
	fmt.Printf("seeds: %d random (%d stagnant auto-resampled) + %d vortex-ring\n",
		nSeeds, resampled, len(ring))
	fmt.Printf("main vortex core at (%.3f, %.3f, %.3f)\n", core3d.X, core3d.Y, core3d.Z)

	it := NewIntegrator()
	lines := make([]Streamline, 0, len(seeds))
	for _, s := range seeds[:nSeeds] {
		lines = append(lines, it.Integrate(s))
	}
	ringIt := it
	ringIt.MaxArc = 10 // short arcs keep the tube bundle readable
	for _, s := range seeds[nSeeds:] {
		sl := ringIt.IntegrateBi(s)
		sl.Highlight = true
		lines = append(lines, sl)
	}

	if err := render3D(lines, "out/streamlines3d.png", 1000, 800); err != nil {
		panic(err)
	}
	fmt.Println("wrote out/streamlines3d.png")

	const zPlane = math.Pi
	core, err := renderSlice(lines, "out/slice.png", zPlane,
		domainMin, domainMin, domainMax-domainMin, 720)
	if err != nil {
		panic(err)
	}
	fmt.Printf("wrote out/slice.png (vortex core at %.3f, %.3f, %.3f)\n",
		core.X, core.Y, core.Z)

	// Local zoom: re-render a small window around the vortex core.
	const zoomSpan = 2.2
	_, err = renderSlice(lines, "out/zoom.png", zPlane,
		core.X-zoomSpan/2, core.Y-zoomSpan/2, zoomSpan, 720)
	if err != nil {
		panic(err)
	}
	fmt.Println("wrote out/zoom.png")
}
