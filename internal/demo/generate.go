package demo

import (
	"fmt"
	"math"
	"math/rand"

	"sonarviz/internal/sonar"
)

type material struct {
	name string
	base float64
}

type hit struct {
	t      float64
	normal [3]float64
	mat    material
}

var (
	seabed   = material{"seabed", 11}
	deck     = material{"deck", 24}
	bulkhead = material{"bulkhead", 19}
	tank     = material{"tank", 29}
	panel    = material{"panel", 17}
)

// Samples creates a deterministic fan-sonar survey. The sensor moves along
// world +x at y=0; a wreck sits at y=2.4..5.0, with a vertical cylinder tank.
// Unresolved seabed behind the wreck remains genuinely empty.
func Samples() []sonar.Sample {
	rng := rand.New(rand.NewSource(20261130))
	const pings = 92
	const beams = 125
	elevations := []float64{-22, -30, -39, -49, -61}
	samples := make([]sonar.Sample, 0, pings*beams*len(elevations))
	for ping := 0; ping < pings; ping++ {
		u := float64(ping) / float64(pings-1)
		pose := sonar.Pose{
			X:       -9 + 18*u,
			Y:       0.25 * math.Sin(2*math.Pi*u),
			Z:       0,
			Heading: 0,
		}
		for _, elevationDeg := range elevations {
			for beam := 0; beam < beams; beam++ {
				b := float64(beam)/float64(beams-1)*2 - 1
				azimuth := b * (78 * math.Pi / 180)
				elevation := (elevationDeg + rng.NormFloat64()*0.12) * math.Pi / 180
				azimuth += rng.NormFloat64() * 0.00045
				d := [3]float64{
					math.Cos(elevation) * math.Cos(azimuth),
					math.Cos(elevation) * math.Sin(azimuth),
					math.Sin(elevation),
				}
				origin := [3]float64{pose.X, pose.Y, pose.Z}
				h, ok := cast(origin, d)
				if !ok || rng.Float64() < 0.012 {
					continue
				}
				slant := h.t
				incidence := math.Abs(d[0]*h.normal[0] + d[1]*h.normal[1] + d[2]*h.normal[2])
				intensity := h.mat.base + 21*incidence - 0.75*(slant-4) + rng.NormFloat64()*3.2
				if rng.Float64() < 0.13 {
					intensity -= 13 + 13*rng.Float64()
				}
				samples = append(samples, sonar.Sample{
					Time:      u*74 + rng.Float64()*0.01,
					Range:     slant,
					Azimuth:   azimuth,
					Elevation: elevation,
					Intensity: intensity,
					Pose:      pose,
				})
			}
		}
	}
	samples = append(samples, hullClutter(rng, pings)...)
	return samples
}

func cast(origin, direction [3]float64) (hit, bool) {
	best := hit{t: math.Inf(1)}
	consider := func(h hit, ok bool) {
		if ok && h.t > 0.28 && h.t < best.t {
			best = h
		}
	}
	consider(zPlane(origin, direction, -12, -60, 60, -25, 25, [3]float64{0, 0, 1}, seabed))
	consider(zPlane(origin, direction, -7.15, -4.2, 4.2, 2.4, 5.0, [3]float64{0, 0, 1}, deck))
	consider(yPlane(origin, direction, 2.4, -4.2, 4.2, -10.2, -7.15, [3]float64{0, -1, 0}, bulkhead))
	consider(yPlane(origin, direction, 5.0, -4.2, 4.2, -10.2, -7.15, [3]float64{0, 1, 0}, bulkhead))
	consider(xPlane(origin, direction, -4.2, 2.4, 5.0, -10.2, -7.15, [3]float64{-1, 0, 0}, bulkhead))
	consider(xPlane(origin, direction, 4.2, 2.4, 5.0, -10.2, -7.15, [3]float64{1, 0, 0}, bulkhead))
	consider(tiltedPanel(origin, direction))
	consider(verticalCylinder(origin, direction, 1.3, 3.55, 0.85, -7.15, -4.1, tank))
	return best, !math.IsInf(best.t, 1)
}

func zPlane(o, d [3]float64, z, x0, x1, y0, y1 float64, n [3]float64, m material) (hit, bool) {
	if math.Abs(d[2]) < 1e-9 {
		return hit{}, false
	}
	t := (z - o[2]) / d[2]
	x, y := o[0]+t*d[0], o[1]+t*d[1]
	if t <= 0 || x < x0 || x > x1 || y < y0 || y > y1 {
		return hit{}, false
	}
	return hit{t: t, normal: n, mat: m}, true
}

func yPlane(o, d [3]float64, y, x0, x1, z0, z1 float64, n [3]float64, m material) (hit, bool) {
	if math.Abs(d[1]) < 1e-9 {
		return hit{}, false
	}
	t := (y - o[1]) / d[1]
	x, z := o[0]+t*d[0], o[2]+t*d[2]
	if t <= 0 || x < x0 || x > x1 || z < z0 || z > z1 {
		return hit{}, false
	}
	return hit{t: t, normal: n, mat: m}, true
}

func xPlane(o, d [3]float64, x, y0, y1, z0, z1 float64, n [3]float64, m material) (hit, bool) {
	if math.Abs(d[0]) < 1e-9 {
		return hit{}, false
	}
	t := (x - o[0]) / d[0]
	y, z := o[1]+t*d[1], o[2]+t*d[2]
	if t <= 0 || y < y0 || y > y1 || z < z0 || z > z1 {
		return hit{}, false
	}
	return hit{t: t, normal: n, mat: m}, true
}

func tiltedPanel(o, d [3]float64) (hit, bool) {
	// A 58-degree bulkhead at x=2.1 gives a non-horizontal structure with
	// distinctly oblique incidence, useful for checking the colour scale.
	anchor := [3]float64{2.1, 3.15, -8.8}
	n := normalize([3]float64{math.Cos(58 * math.Pi / 180), 0, math.Sin(58 * math.Pi / 180)})
	den := d[0]*n[0] + d[1]*n[1] + d[2]*n[2]
	if math.Abs(den) < 1e-9 {
		return hit{}, false
	}
	t := ((anchor[0]-o[0])*n[0] + (anchor[1]-o[1])*n[1] + (anchor[2]-o[2])*n[2]) / den
	p := [3]float64{o[0] + t*d[0], o[1] + t*d[1], o[2] + t*d[2]}
	if t <= 0 || p[1] < 2.55 || p[1] > 4.4 || p[2] < -10.1 || p[2] > -7.2 {
		return hit{}, false
	}
	return hit{t: t, normal: n, mat: panel}, true
}

func verticalCylinder(o, d [3]float64, cx, cy, radius, z0, z1 float64, m material) (hit, bool) {
	ox, oy := o[0]-cx, o[1]-cy
	a := d[0]*d[0] + d[1]*d[1]
	b := 2 * (ox*d[0] + oy*d[1])
	c := ox*ox + oy*oy - radius*radius
	disc := b*b - 4*a*c
	if a < 1e-12 || disc < 0 {
		return hit{}, false
	}
	root := math.Sqrt(disc)
	for _, t := range []float64{(-b - root) / (2 * a), (-b + root) / (2 * a)} {
		if t <= 0 {
			continue
		}
		p := [3]float64{o[0] + t*d[0], o[1] + t*d[1], o[2] + t*d[2]}
		if p[2] < z0 || p[2] > z1 {
			continue
		}
		n := normalize([3]float64{p[0] - cx, p[1] - cy, 0})
		return hit{t: t, normal: n, mat: m}, true
	}
	return hit{}, false
}

func hullClutter(rng *rand.Rand, pings int) []sonar.Sample {
	const count = 900
	out := make([]sonar.Sample, 0, count)
	for i := 0; i < count; i++ {
		u := rng.Float64()
		pose := sonar.Pose{X: -9 + 18*u, Y: 0.25 * math.Sin(2*math.Pi*u)}
		y := rng.NormFloat64() * 0.38
		z := -4.5 - rng.Float64()*7.2
		dx, dy, dz := 0.04*rng.NormFloat64(), y-pose.Y, z-pose.Z
		slant := math.Sqrt(dx*dx + dy*dy + dz*dz)
		out = append(out, sonar.Sample{
			Time:      u*74 + rng.Float64()*0.02,
			Range:     slant,
			Azimuth:   math.Atan2(dy, dx),
			Elevation: math.Asin(dz / slant),
			Intensity: 34 + 18*rng.Float64(),
			Pose:      pose,
		})
	}
	return out
}

func normalize(v [3]float64) [3]float64 {
	n := math.Sqrt(v[0]*v[0] + v[1]*v[1] + v[2]*v[2])
	if n == 0 {
		return v
	}
	return [3]float64{v[0] / n, v[1] / n, v[2] / n}
}

// CSVHeader and CSVRow provide a compact, standard-library-only export of the
// synthetic input for reproducible command-line runs.
func CSVHeader() string {
	return "time,range,azimuth_deg,elevation_deg,intensity,sensor_x,sensor_y,sensor_z,heading_deg\n"
}

func CSVRow(s sonar.Sample) string {
	return fmt.Sprintf("%.5f,%.6f,%.6f,%.6f,%.4f,%.6f,%.6f,%.6f,%.6f\n",
		s.Time, s.Range, s.Azimuth*180/math.Pi, s.Elevation*180/math.Pi,
		s.Intensity, s.Pose.X, s.Pose.Y, s.Pose.Z, s.Pose.Heading*180/math.Pi)
}
