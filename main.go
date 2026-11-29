package main

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

const (
	outW, outH = 1200, 900
	ss         = 2 // supersampling factor
	nSamples   = 2600
)

type scene struct {
	name    string
	camPos  Vec3
	target  Vec3
	fov     float64
	ambient float64
	shadow  bool // sketch umbra volume
}

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	orb := NewOrbit()
	sun := V(0.82, 0.30, 0.42).Norm()
	tTotal := orb.Period * 1.15

	pts := make([]Vec3, nSamples)
	ts := make([]float64, nSamples)
	for k := range pts {
		ts[k] = float64(k) / float64(nSamples-1) * tTotal
		pts[k] = orb.PosAt(ts[k])
	}

	burns := []Burn{
		{Name: "B1", T: orb.Period},
		{Name: "B2", T: orb.TimeOfTrueAnomaly(math.Pi)},
		{Name: "B3", T: orb.TimeOfTrueAnomaly(3 * math.Pi / 2)},
	}
	for i := range burns {
		burns[i].Pos = orb.PosAt(burns[i].T)
	}

	scenes := []scene{
		{name: "near_earth.png", camPos: sph(2.6, 10, 14), fov: 55, ambient: 0.02},
		{name: "wide_orbit.png", camPos: sph(7.0, 0, 20), fov: 38, ambient: 0.02, shadow: true},
		{
			name:    "night_orbit.png",
			camPos:  sun.Cross(V(0, 0, 1)).Norm().Add(V(0, 0, 0.35)).Norm().Mul(3.4).Add(sun.Mul(-0.45)),
			target:  sun.Mul(-0.75),
			fov:     45,
			ambient: 0.07,
			shadow:  true,
		},
	}

	for _, sc := range scenes {
		cam := NewCamera(sc.camPos, sc.target, sc.fov, outW*ss, outH*ss)
		f := NewFrame(outW*ss, outH*ss)
		drawStars(f, 42)
		if sc.shadow {
			drawShadowVolume(f, cam, sun)
		}
		drawEarth(f, cam, sun, sc.ambient)
		// freeze the globe depth as the occlusion reference for the orbit
		f.ZOccl = append([]float64(nil), f.Z...)
		drawOrbit(f, cam, orb, pts, ts, tTotal, sun)
		for _, b := range burns {
			drawBurn(f, cam, b, ss)
		}
		img := f.ToImage(ss)
		path := filepath.Join(outDir, sc.name)
		fp, err := os.Create(path)
		must(err)
		must(png.Encode(fp, img))
		fp.Close()
		fmt.Println("wrote", path)
		checkOcclusion(f, cam, pts, sc.name)
	}

	checkAltitudeInvariance(orb, ts)
	for _, b := range burns {
		alt := (b.Pos.Len() - earthR) * earthKM
		fmt.Printf("burn %s: t=%.3f T, alt=%.0f km\n", b.Name, b.T/orb.Period, alt)
	}
}

// sph places a camera on a sphere around the origin (dist, azimuth, elevation
// in degrees). Camera rotation is view-only; orbit geometry is untouched.
func sph(dist, azDeg, elDeg float64) Vec3 {
	az, el := rad(azDeg), rad(elDeg)
	return V(dist*math.Cos(el)*math.Cos(az), dist*math.Cos(el)*math.Sin(az), dist*math.Sin(el))
}

func drawOrbit(f *Frame, cam *Camera, orb *Orbit, pts []Vec3, ts []float64,
	tTotal float64, sun Vec3) {
	colAt := func(k int) [3]float64 {
		h := 0.52 + 0.40*(ts[k]/tTotal) // time gradient: cyan -> magenta
		r, g, b := hsv2rgb(h, 0.85, 1.0)
		s := shadowFactor(pts[k], sun)
		// umbra floor: shadowed arc stays faintly visible with a violet cast
		eff := 0.18 + 0.82*s
		return [3]float64{
			r*eff + 0.12*(1-s),
			g*eff + 0.04*(1-s),
			b*eff + 0.20*(1-s),
		}
	}
	for k := 0; k+1 < len(pts); k++ {
		c0, c1 := colAt(k), colAt(k+1)
		s0 := shadowFactor(pts[k], sun)
		f.glowSeg3(cam, pts[k], pts[k+1], 7*ss, 0.03+0.08*s0, c0, c1)
		f.drawSeg3(cam, pts[k], pts[k+1], 2.4*ss, c0, c1)
	}
}

// checkOcclusion verifies no occluded sample was painted over the globe.
func checkOcclusion(f *Frame, cam *Camera, pts []Vec3, name string) {
	viol, occ := 0, 0
	for _, p := range pts {
		if !cam.Occluded(p) {
			continue
		}
		occ++
		x, y, z, ok := cam.Project(p)
		if !ok {
			continue
		}
		ix, iy := int(x), int(y)
		if ix < 0 || iy < 0 || ix >= f.W || iy >= f.H {
			continue
		}
		zb := f.Z[iy*f.W+ix]
		// a finite buffer depth farther than the occluded point means the
		// point would have been painted over the globe; +Inf just means the
		// projection fell in the 1px limb ring outside the disc
		if !math.IsInf(zb, 1) && zb > z+1e-9 {
			viol++
		}
	}
	fmt.Printf("check occlusion [%s]: %d occluded samples, %d violations\n", name, occ, viol)
}

// checkAltitudeInvariance rotates the camera and confirms that the orbit's
// relative altitude, reconstructed through each view, stays identical.
func checkAltitudeInvariance(orb *Orbit, ts []float64) {
	maxDev := 0.0
	for _, az := range []float64{0, 90, 210} {
		cam := NewCamera(sph(5, az, 30), V(0, 0, 0), 40, outW, outH)
		for _, t := range ts {
			p := orb.PosAt(t)
			x, y, z, ok := cam.Project(p)
			if !ok {
				continue
			}
			back := cam.Unproject(x, y, z)
			dev := math.Abs((back.Len()-earthR)-(p.Len()-earthR)) * earthKM
			if dev > maxDev {
				maxDev = dev
			}
		}
	}
	fmt.Printf("check altitude invariance under camera rotation: max dev %.2e km\n", maxDev)
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
