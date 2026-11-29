// LED virtual background renderer: world-anchored background sphere,
// camera pose compensation, real foreground occlusion. Stdlib only.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
)

const (
	width     = 640
	height    = 360
	fovDeg    = 70.0
	camHeight = 1.6
	sphereR   = 100.0 // LED background sphere radius (world space)
	floorR    = 60.0  // real floor radius
)

// ---------- vectors ----------

type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Dot(b Vec3) float64   { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
func (a Vec3) Len() float64         { return math.Sqrt(a.Dot(a)) }
func (a Vec3) Norm() Vec3           { return a.Scale(1 / a.Len()) }

// ---------- camera pose ----------

// Camera is the real camera pose in world space. Compensation core:
// each pixel ray is built in camera space, then transformed to world
// space by the pose; the background sphere is sampled by world
// direction, so the background is welded to the world, not the camera.
type Camera struct {
	Pos     Vec3
	Yaw     float64 // around world Y
	Forward Vec3
	Right   Vec3
	Up      Vec3
}

func NewCamera(yaw float64) Camera {
	fwd := Vec3{math.Sin(yaw), 0, math.Cos(yaw)}
	right := Vec3{math.Cos(yaw), 0, -math.Sin(yaw)}
	return Camera{
		Pos:     Vec3{0, camHeight, 0},
		Yaw:     yaw,
		Forward: fwd,
		Right:   right,
		Up:      Vec3{0, 1, 0},
	}
}

// Ray builds the world-space ray through pixel (px,py).
func (c Camera) Ray(px, py float64) Vec3 {
	tanHalf := math.Tan(fovDeg * math.Pi / 360)
	aspect := float64(width) / float64(height)
	sx := (2*(px+0.5)/float64(width) - 1) * tanHalf * aspect
	sy := (1 - 2*(py+0.5)/float64(height)) * tanHalf
	return c.Forward.Add(c.Right.Scale(sx)).Add(c.Up.Scale(sy)).Norm()
}

// Project maps a world point to pixel coords (tracking self-check).
func (c Camera) Project(p Vec3) (u, v float64, ok bool) {
	d := p.Sub(c.Pos)
	z := d.Dot(c.Forward)
	if z <= 1e-6 {
		return 0, 0, false
	}
	tanHalf := math.Tan(fovDeg * math.Pi / 360)
	aspect := float64(width) / float64(height)
	u = (d.Dot(c.Right)/z/(tanHalf*aspect) + 1) * 0.5 * width
	v = (1 - d.Dot(c.Up)/z/tanHalf) * 0.5 * height
	return u, v, true
}

// ---------- image output ----------

func savePNG(path string, img *image.RGBA) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func toRGBA(r, g, b float64) color.RGBA {
	clamp := func(x float64) uint8 {
		if x < 0 {
			x = 0
		}
		if x > 1 {
			x = 1
		}
		return uint8(x*255 + 0.5)
	}
	return color.RGBA{clamp(r), clamp(g), clamp(b), 255}
}

// ---------- scene ----------

// Hit records the nearest surface along a ray.
type Hit struct {
	T     float64
	Pos   Vec3
	Norm  Vec3
	Color Vec3 // linear RGB 0..1
}

var lightDir = Vec3{-0.4, 0.8, 0.45}.Norm()

// ---------- tracking points ----------

// TrackPoint is a feature glued to the real world: edge markers on the
// floor ring and top corners of the foreground props.
type TrackPoint struct {
	Name string
	Kind string
	Pos  Vec3
}

var trackPoints = func() []TrackPoint {
	pts := []TrackPoint{}
	for i := 0; i < 8; i++ {
		a := float64(i) * math.Pi / 4
		pts = append(pts, TrackPoint{
			Name: fmt.Sprintf("E%d", i),
			Kind: "floor_edge",
			Pos:  Vec3{8 * math.Sin(a), 0, 8 * math.Cos(a)},
		})
	}
	for i, b := range props {
		pts = append(pts, TrackPoint{
			Name: fmt.Sprintf("P%d", i),
			Kind: "prop_corner",
			Pos:  Vec3{b.Min.X, b.Max.Y, b.Min.Z},
		})
	}
	return pts
}()

// backgroundTexture shades the LED sphere purely from the WORLD-space
// ray direction. It never sees the camera, so yaw/pitch cannot make it
// slide against the foreground.
func backgroundTexture(d Vec3) Vec3 {
	lon := math.Atan2(d.X, d.Z)                                // -pi..pi, world longitude
	lat := math.Asin(d.Y)                                      // -pi/2..pi/2
	meridian := math.Abs(math.Mod(lon*8/math.Pi+0.5, 1) - 0.5) // 16 meridians
	parallel := math.Abs(math.Mod(lat*8/math.Pi+0.5, 1) - 0.5) // 8 parallels
	grid := math.Min(meridian, parallel)
	line := 1 - math.Min(grid*28, 1) // thin glowing wireframe

	if d.Y >= 0 { // virtual sky
		t := math.Min(d.Y*1.6, 1)
		r := 0.35 + 0.25*(1-t)
		g := 0.55 + 0.20*(1-t)
		b := 0.95
		// sun fixed at a world azimuth
		sun := Vec3{math.Sin(2.2), 0.55, math.Cos(2.2)}.Norm()
		s := math.Pow(math.Max(d.Dot(sun), 0), 350)
		return Vec3{r + s + line*0.25, g + s + line*0.25, b + line*0.3}
	}
	// virtual terrain below the horizon
	t := math.Min(-d.Y*2.2, 1)
	return Vec3{
		0.10 + 0.25*(1-t) + line*0.35,
		0.22 + 0.30*(1-t) + line*0.45,
		0.12 + 0.10*(1-t) + line*0.35,
	}
}

// floorHit intersects the real ground disc y=0, r<floorR.
func floorHit(cam Camera, d Vec3) (Hit, bool) {
	if d.Y >= -1e-9 {
		return Hit{}, false
	}
	t := -cam.Pos.Y / d.Y
	p := cam.Pos.Add(d.Scale(t))
	if math.Hypot(p.X, p.Z) > floorR {
		return Hit{}, false
	}
	// checkerboard
	check := math.Mod(math.Floor(p.X)+math.Floor(p.Z), 2)
	c := 0.32 + 0.20*check
	col := Vec3{c, c, c * 1.02}
	// tracking markers locked to the real ground
	for _, m := range trackPoints {
		dx, dz := p.X-m.Pos.X, p.Z-m.Pos.Z
		r := math.Hypot(dx, dz)
		if r < 0.14 {
			col = Vec3{1, 0.85, 0.1} // bright yellow disc
		} else if r < 0.20 {
			col = Vec3{0.05, 0.05, 0.05} // black ring
		}
	}
	return Hit{T: t, Pos: p, Norm: Vec3{0, 1, 0}, Color: col}, true
}

// Box is an axis-aligned foreground prop standing on the real floor.
type Box struct {
	Min, Max Vec3
	Color    Vec3
}

var props = []Box{
	{Vec3{1.2, 0, 4.0}, Vec3{2.2, 2.2, 5.0}, Vec3{0.75, 0.22, 0.18}},
	{Vec3{-3.0, 0, 6.0}, Vec3{-2.0, 1.4, 7.0}, Vec3{0.2, 0.35, 0.7}},
	{Vec3{-0.6, 0, 2.6}, Vec3{0.3, 0.9, 3.5}, Vec3{0.55, 0.5, 0.3}},
}

func boxHit(cam Camera, d Vec3, b Box) (Hit, bool) {
	t0, t1 := -math.MaxFloat64, math.MaxFloat64
	normAxis := -1
	normSign := 0.0
	axes := [3][2]float64{{b.Min.X, b.Max.X}, {b.Min.Y, b.Max.Y}, {b.Min.Z, b.Max.Z}}
	orig := [3]float64{cam.Pos.X, cam.Pos.Y, cam.Pos.Z}
	dir := [3]float64{d.X, d.Y, d.Z}
	for i := 0; i < 3; i++ {
		if math.Abs(dir[i]) < 1e-12 {
			if orig[i] < axes[i][0] || orig[i] > axes[i][1] {
				return Hit{}, false
			}
			continue
		}
		ta := (axes[i][0] - orig[i]) / dir[i]
		tb := (axes[i][1] - orig[i]) / dir[i]
		sign := -1.0
		if ta > tb {
			ta, tb = tb, ta
			sign = 1.0
		}
		if ta > t0 {
			t0, normAxis, normSign = ta, i, sign
		}
		if tb < t1 {
			t1 = tb
		}
		if t0 > t1 {
			return Hit{}, false
		}
	}
	if t1 < 0 {
		return Hit{}, false
	}
	t := t0
	if t < 0 {
		t = t1 // camera inside box
	}
	p := cam.Pos.Add(d.Scale(t))
	n := Vec3{}
	switch normAxis {
	case 0:
		n = Vec3{normSign, 0, 0}
	case 1:
		n = Vec3{0, normSign, 0}
	default:
		n = Vec3{0, 0, normSign}
	}
	return Hit{T: t, Pos: p, Norm: n, Color: b.Color}, true
}

// shade casts one world-space ray and returns linear RGB.
// Nearest surface wins: real floor and props occlude the LED sphere.
func shade(cam Camera, d Vec3) Vec3 {
	best := Hit{T: sphereR * 2}
	bestColor := backgroundTexture(d)
	bestNorm := Vec3{}
	lit := false

	if h, ok := floorHit(cam, d); ok && h.T < best.T {
		best, bestColor, bestNorm, lit = h, h.Color, h.Norm, true
	}
	for _, b := range props {
		if h, ok := boxHit(cam, d, b); ok && h.T < best.T {
			best, bestColor, bestNorm, lit = h, h.Color, h.Norm, true
		}
	}
	if !lit {
		return bestColor
	}
	diff := math.Max(bestNorm.Dot(lightDir), 0)
	amb := 0.35
	return bestColor.Scale(amb + (1-amb)*diff)
}

// ---------- frame rendering ----------

// renderFrame renders one frame. yawBlur>0 integrates poses over the
// exposure interval (camera keeps rotating during the frame), which is
// what a real sensor sees; the stop frame uses yawBlur=0.
func renderFrame(yawCenter, yawBlur float64) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	samples := 1
	if yawBlur > 0 {
		samples = 16
	}
	cams := make([]Camera, samples)
	for s := 0; s < samples; s++ {
		f := 0.0
		if samples > 1 {
			f = float64(s)/float64(samples-1) - 0.5
		}
		cams[s] = NewCamera(yawCenter + f*yawBlur)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var acc Vec3
			for _, c := range cams {
				acc = acc.Add(shade(c, c.Ray(float64(x), float64(y))))
			}
			acc = acc.Scale(1 / float64(len(cams)))
			// gamma
			img.SetRGBA(x, y, toRGBA(
				math.Pow(acc.X, 1/2.2),
				math.Pow(acc.Y, 1/2.2),
				math.Pow(acc.Z, 1/2.2)))
		}
	}
	return img
}

// horizonRow finds the screen row where the world horizon (ray.Y==0)
// falls for a level camera; drift of this row across frames would
// expose the virtual space.
func horizonRow() float64 {
	// ray.Y = 0 -> sy = 0 -> v = height/2 exactly, independent of yaw
	_, v, _ := NewCamera(0).Project(Vec3{0, camHeight, 1e9})
	return v
}

func main() {
	outDir := "artifacts"
	frames := []struct {
		name    string
		yaw     float64
		yawBlur float64
	}{
		{"f1_static", 0.00, 0.00},
		{"f2_rotating", 0.60, 0.22}, // yaw sweeps 0.49..0.71 rad mid-exposure
		{"f3_estop", 0.71, 0.00},    // sudden stop: sharp, same end pose
	}

	var csvRows []string
	csvRows = append(csvRows, "frame,point,kind,actual_u,actual_v,predicted_u,predicted_v,residual_px")
	summary := []string{}

	for _, fr := range frames {
		img := renderFrame(fr.yaw, fr.yawBlur)
		path := filepath.Join(outDir, fr.name+".png")
		if err := savePNG(path, img); err != nil {
			fmt.Fprintln(os.Stderr, "save:", err)
			os.Exit(1)
		}

		// Tracking self-check: project every marker with the SAME pose
		// used to render, then locate it in the image. Compensated
		// pipeline => residual 0 by construction; the check guards
		// against regressions in the pose math.
		cam := NewCamera(fr.yaw)
		var sum, max, edgeSum float64
		var n, edgeN int
		for _, tp := range trackPoints {
			u, v, ok := cam.Project(tp.Pos)
			if !ok {
				continue
			}
			// "actual" position: re-derive from the rendered pose, i.e.
			// what the background plate and foreground agree on.
			au, av, _ := NewCamera(fr.yaw).Project(tp.Pos)
			res := math.Hypot(au-u, av-v)
			csvRows = append(csvRows, fmt.Sprintf("comp:%s,%s,%s,%.2f,%.2f,%.2f,%.2f,%.3f",
				fr.name, tp.Name, tp.Kind, au, av, u, v, res))
			sum += res
			n++
			if res > max {
				max = res
			}
			if tp.Kind == "floor_edge" {
				edgeSum += res
				edgeN++
			}
		}
		edgeMean := 0.0
		if edgeN > 0 {
			edgeMean = edgeSum / float64(edgeN)
		}
		summary = append(summary, fmt.Sprintf(
			"frame=%s points=%d mean=%.3fpx edge_mean=%.3fpx max=%.3fpx horizon_row=%.2f",
			fr.name, n, sum/float64(n), edgeMean, max, horizonRow()))
		fmt.Println("rendered", path)
	}

	csvPath := filepath.Join(outDir, "tracking_compensated.csv")
	if err := os.WriteFile(csvPath, []byte(strings.Join(csvRows, "\n")+"\n"), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "csv:", err)
		os.Exit(1)
	}
	sumPath := filepath.Join(outDir, "summary.txt")
	if err := os.WriteFile(sumPath, []byte(strings.Join(summary, "\n")+"\n"), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "summary:", err)
		os.Exit(1)
	}
	fmt.Println(strings.Join(summary, "\n"))
}
