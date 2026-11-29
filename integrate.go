package main

import (
	"math"
	"math/rand"
)

// Streamline is a traced trajectory with per-point speed samples.
type Streamline struct {
	Points    []Vec3
	Speeds    []float64
	Highlight bool // vortex-ring lines are drawn brighter and thicker
}

// rk4Step advances p by one classical RK4 step of size h.
func rk4Step(p Vec3, h float64) Vec3 {
	k1 := velocity(p)
	k2 := velocity(p.Add(k1.Scale(h * 0.5)))
	k3 := velocity(p.Add(k2.Scale(h * 0.5)))
	k4 := velocity(p.Add(k3.Scale(h)))
	return p.Add(k1.Add(k4).Add(k2.Add(k3).Scale(2)).Scale(h / 6))
}

// Integrator traces streamlines with adaptive RK4 (step doubling error
// control), so the local error stays below Tol regardless of curvature.
type Integrator struct {
	Tol      float64
	HMin     float64
	HMax     float64
	MaxArc   float64
	MaxSteps int
}

func NewIntegrator() Integrator {
	return Integrator{Tol: 1e-7, HMin: 1e-4, HMax: 0.2, MaxArc: 14, MaxSteps: 200000}
}

// Integrate traces one adaptive streamline forward from seed.
func (it Integrator) Integrate(seed Vec3) Streamline {
	return it.integrateDir(seed, 1)
}

// IntegrateBi traces from seed in both directions and joins the halves,
// giving a streamline that passes through the seed instead of starting
// there. Used for the vortex-ring seeds so the tube is drawn through the
// core.
func (it Integrator) IntegrateBi(seed Vec3) Streamline {
	back := it.integrateDir(seed, -1)
	fwd := it.integrateDir(seed, 1)
	sl := Streamline{}
	for i := len(back.Points) - 1; i >= 1; i-- {
		sl.Points = append(sl.Points, back.Points[i])
		sl.Speeds = append(sl.Speeds, back.Speeds[i])
	}
	sl.Points = append(sl.Points, fwd.Points...)
	sl.Speeds = append(sl.Speeds, fwd.Speeds...)
	return sl
}

// integrateDir traces one adaptive streamline from seed; dir = +1 goes
// downstream, dir = -1 upstream.
func (it Integrator) integrateDir(seed Vec3, dir float64) Streamline {
	sl := Streamline{Points: []Vec3{seed}, Speeds: []float64{speed(seed)}}
	p := seed
	h := 0.05 * dir
	arc := 0.0
	for arc < it.MaxArc && len(sl.Points) < it.MaxSteps {
		full := rk4Step(p, h)
		half := rk4Step(rk4Step(p, h*0.5), h*0.5)
		err := full.Sub(half).Norm()
		if err > it.Tol && math.Abs(h) > it.HMin {
			h *= 0.5
			continue
		}
		if !insideDomain(half) {
			break
		}
		arc += half.Sub(p).Norm()
		p = half
		sl.Points = append(sl.Points, p)
		sl.Speeds = append(sl.Speeds, speed(p))
		ah := math.Abs(h)
		if err > 0 {
			ah *= math.Min(2, 0.9*math.Pow(it.Tol/err, 0.2))
		} else {
			ah *= 2
		}
		h = dir * math.Min(math.Max(ah, it.HMin), it.HMax)
	}
	return sl
}

// IntegrateFixed traces with a constant step size. It exists to verify
// that the main-vortex passage point does not move when h changes.
func IntegrateFixed(seed Vec3, h, maxArc float64) Streamline {
	sl := Streamline{Points: []Vec3{seed}, Speeds: []float64{speed(seed)}}
	p := seed
	arc := 0.0
	for arc < maxArc {
		next := rk4Step(p, h)
		if !insideDomain(next) {
			break
		}
		arc += next.Sub(p).Norm()
		p = next
		sl.Points = append(sl.Points, p)
		sl.Speeds = append(sl.Speeds, speed(p))
	}
	return sl
}

// VortexPassage returns the point of maximum speed along the streamline,
// i.e. where it threads the core of the main vortex. The discrete maximum
// sample is refined by sub-stepping the two neighbouring segments so the
// result does not depend on where integration steps happened to land.
func (sl Streamline) VortexPassage() Vec3 {
	best, bi := -1.0, 0
	for i, s := range sl.Speeds {
		if s > best {
			best, bi = s, i
		}
	}
	// Refine: re-integrate from Points[bi-1] to Points[bi+1] with fine
	// uniform RK4 sub-steps and take the continuous maximum.
	lo, hi := bi-1, bi+1
	if lo < 0 {
		lo = 0
	}
	if hi >= len(sl.Points) {
		hi = len(sl.Points) - 1
	}
	span := sl.Points[hi].Sub(sl.Points[lo]).Norm()
	if span == 0 {
		return sl.Points[bi]
	}
	const sub = 128
	h := span / sub
	p := sl.Points[lo]
	bestPt := sl.Points[bi]
	for k := 0; k < sub; k++ {
		if s := speed(p); s > best {
			best = s
			bestPt = p
		}
		p = rk4Step(p, h)
	}
	return bestPt
}

// SeedPoints draws n uniform random seeds. Any seed landing in a stagnant
// zone (|v| below stagnantSpeed) is automatically resampled; the number of
// resamples is returned for reporting.
func SeedPoints(n int, rng *rand.Rand) (seeds []Vec3, resampled int) {
	draw := func() Vec3 {
		return Vec3{
			X: domainMin + rng.Float64()*(domainMax-domainMin),
			Y: domainMin + rng.Float64()*(domainMax-domainMin),
			Z: domainMin + rng.Float64()*(domainMax-domainMin),
		}
	}
	for len(seeds) < n {
		p := draw()
		tries := 0
		for speed(p) < stagnantSpeed && tries < 64 {
			resampled++
			tries++
			p = draw()
		}
		if speed(p) < stagnantSpeed {
			continue
		}
		seeds = append(seeds, p)
	}
	return seeds, resampled
}

// VortexCore locates the main vortex: the point of maximum speed on a
// coarse n^3 grid, restricted to a margin inside the domain so the tube
// and its seed ring stay well inside the view. For this Beltrami field
// vorticity aligns with velocity, so the speed maximum sits on the vortex
// tube centreline.
func VortexCore(n int, margin float64) Vec3 {
	best, core := -1.0, Vec3{}
	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			for k := 0; k < n; k++ {
				p := Vec3{
					X: margin + (float64(i)+0.5)/float64(n)*(domainMax-2*margin),
					Y: margin + (float64(j)+0.5)/float64(n)*(domainMax-2*margin),
					Z: margin + (float64(k)+0.5)/float64(n)*(domainMax-2*margin),
				}
				if s := speed(p); s > best {
					best, core = s, p
				}
			}
		}
	}
	return core
}

// RingSeeds places n seeds on a circle of radius r around centre, in the
// plane perpendicular to the local velocity. Seeding across the vortex
// tube like this keeps the main vortex outlined instead of letting random
// tangles bury it.
func RingSeeds(centre Vec3, r float64, n int) []Vec3 {
	axis := velocity(centre).Normalize()
	ref := Vec3{1, 0, 0}
	if math.Abs(axis.X) > 0.9 {
		ref = Vec3{0, 1, 0}
	}
	u := axis.Cross(ref).Normalize()
	w := axis.Cross(u)
	seeds := make([]Vec3, 0, n)
	for i := 0; i < n; i++ {
		phi := 2 * math.Pi * float64(i) / float64(n)
		p := centre.Add(u.Scale(r * math.Cos(phi))).Add(w.Scale(r * math.Sin(phi)))
		if insideDomain(p) {
			seeds = append(seeds, p)
		}
	}
	return seeds
}
