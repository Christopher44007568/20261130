// Package demo builds a deterministic live-action-like plate sequence for the
// tracker. It contains no external assets and uses only the standard library.
package demo

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"

	"tracker/internal/camera"
	"tracker/internal/geom"
	"tracker/internal/render"
	"tracker/internal/tracking"
)

const (
	Width        = 640
	Height       = 480
	CutFrame     = 60
	ActorStart   = 30
	ActorEnd     = 58
	DefaultCount = 100
)

// Generate writes a complete plate sequence into dir.
func Generate(dir string, count int) error {
	if count < 1 {
		return fmt.Errorf("frame count must be positive")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() && filepath.Ext(e.Name()) == ".png" {
			if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	in := camera.DefaultIntrinsics()
	layout := tracking.DefaultLayout()
	for f := 0; f < count; f++ {
		pose := ShotPose(f, in)
		img := renderPlate(f, pose, layout)
		path := filepath.Join(dir, fmt.Sprintf("frame_%03d.png", f))
		file, err := os.Create(path)
		if err != nil {
			return err
		}
		enc := png.Encoder{CompressionLevel: png.BestCompression}
		err = enc.Encode(file, img)
		_ = file.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// ShotPose returns the physical camera path used by the synthetic plate.
func ShotPose(frame int, in camera.Intrinsics) camera.Pose {
	up := geom.Vec3{Y: -1}
	if frame < CutFrame {
		f := float64(frame)
		eye := geom.Vec3{
			X: -0.48 + 0.017*f,
			Y: 0.035 * math.Sin(f*0.085),
			Z: -5.30 + 0.004*f,
		}
		target := geom.Vec3{
			X: 0.10 + 0.025*math.Sin(f*0.055),
			Y: 0.01 * math.Cos(f*0.07),
			Z: 0,
		}
		return camera.LookAt(eye, target, up, in)
	}
	f := float64(frame - CutFrame)
	eye := geom.Vec3{
		X: 0.72 - 0.010*f,
		Y: -0.16 + 0.012*math.Sin(f*0.11),
		Z: -4.55 + 0.006*f,
	}
	target := geom.Vec3{X: -0.04, Y: -0.03, Z: 0}
	return camera.LookAt(eye, target, up, in)
}

func renderPlate(frame int, pose camera.Pose, layout []tracking.WorldMarker) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, Width, Height))
	shotOne := frame >= CutFrame
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			c := wallColor(x, y, shotOne, frame)
			i := img.PixOffset(x, y)
			img.Pix[i], img.Pix[i+1], img.Pix[i+2], img.Pix[i+3] = c.R, c.G, c.B, 255
		}
	}
	drawWallBoards(img, pose, shotOne)
	for _, m := range layout {
		drawMarker(img, pose, m)
	}
	drawActor(img, pose, frame)
	vignette(img)
	return img
}

func wallColor(x, y int, shotOne bool, frame int) color.RGBA {
	v := float64(y) / Height
	noise := int(hash(x/2, y/2, frame/3)%7) - 3
	if shotOne {
		r := int(145+32*(1-v)) + noise
		g := int(91+20*(1-v)) + noise
		b := int(53+13*(1-v)) + noise
		return color.RGBA{uint8(clamp(r)), uint8(clamp(g)), uint8(clamp(b)), 255}
	}
	r := int(55+20*(1-v)) + noise
	g := int(70+24*(1-v)) + noise
	b := int(96+29*(1-v)) + noise
	return color.RGBA{uint8(clamp(r)), uint8(clamp(g)), uint8(clamp(b)), 255}
}

func drawWallBoards(img *image.RGBA, pose camera.Pose, shotOne bool) {
	lineColor := render.RGBA(39, 51, 67)
	if shotOne {
		lineColor = render.RGBA(102, 57, 29)
	}
	for x := -5.0; x <= 5.0; x += 0.72 {
		a, az := pose.Project(geom.Vec3{X: x, Y: -3.2, Z: 0})
		b, bz := pose.Project(geom.Vec3{X: x, Y: 3.2, Z: 0})
		if az > 0 && bz > 0 && sane(a) && sane(b) {
			render.Line(img, a.X, a.Y, b.X, b.Y, lineColor, 0.72)
		}
	}
	if shotOne {
		for y := -2.4; y <= 2.4; y += 0.58 {
			a, az := pose.Project(geom.Vec3{X: -5, Y: y, Z: 0})
			b, bz := pose.Project(geom.Vec3{X: 5, Y: y, Z: 0})
			if az > 0 && bz > 0 && sane(a) && sane(b) {
				render.Line(img, a.X, a.Y, b.X, b.Y, lineColor, 0.38)
			}
		}
	}
}

func drawMarker(img *image.RGBA, pose camera.Pose, m tracking.WorldMarker) {
	center, z := pose.Project(geom.Vec3{X: m.World.X, Y: m.World.Y, Z: 0.012})
	if z <= 0 || !sane(center) {
		return
	}
	edge, ez := pose.Project(geom.Vec3{X: m.World.X + 0.14, Y: m.World.Y, Z: 0.012})
	if ez <= 0 || !sane(edge) {
		return
	}
	radius := math.Max(8, geom.Distance(center, edge))
	render.Disk(img, center.X, center.Y, radius+2.5, render.RGBA(8, 10, 14), 0.97)
	white := render.RGBA(237, 240, 238)
	render.Circle(img, center.X, center.Y, radius, white, 0.96)
	render.Circle(img, center.X, center.Y, radius*0.66, white, 0.94)
	render.Circle(img, center.X, center.Y, radius*0.28, white, 0.98)
	for s := 0; s < 3+(m.ID%3); s++ {
		a := 2 * math.Pi * (float64(s)/float64(3+m.ID%3) + 0.08*float64(m.ID))
		r0, r1 := radius*0.35, radius*0.58
		render.Line(img,
			center.X+r0*math.Cos(a), center.Y+r0*math.Sin(a),
			center.X+r1*math.Cos(a), center.Y+r1*math.Sin(a), white, 0.9)
	}
	render.Disk(img, center.X, center.Y, math.Max(1.5, radius*0.11), render.RGBA(230, 232, 228), 0.98)
}

func drawActor(img *image.RGBA, pose camera.Pose, frame int) {
	if frame < ActorStart || frame > ActorEnd {
		return
	}
	t := float64(frame-ActorStart) / float64(ActorEnd-ActorStart)
	x := -1.75 + 2.55*t
	y := 0.50 - 0.05*math.Sin(t*math.Pi)
	center, z := pose.Project(geom.Vec3{X: x, Y: y, Z: -0.42})
	if z <= 0 || !sane(center) {
		return
	}
	rx, ry := 48.0, 94.0
	for py := int(center.Y - ry - 3); py <= int(center.Y+ry+3); py++ {
		for px := int(center.X - rx - 3); px <= int(center.X+rx+3); px++ {
			dx := (float64(px) - center.X) / rx
			dy := (float64(py) - center.Y) / ry
			d := dx*dx + dy*dy
			if d > 1.08 {
				continue
			}
			alpha := 0.97
			if d > 0.88 {
				alpha = 0.65 * (1.08 - d) / 0.20
			}
			if alpha <= 0 {
				continue
			}
			shade := 29 + int(10*(1-d)) + int(hash(px, py, frame)%5)
			c := color.RGBA{uint8(clamp(shade)), uint8(clamp(shade - 2)), uint8(clamp(shade + 1)), 255}
			render.Set(img, px, py, c, alpha)
		}
	}
}

func vignette(img *image.RGBA) {
	cx, cy := Width/2.0, Height/2.0
	maxR := math.Hypot(cx, cy)
	for y := 0; y < Height; y++ {
		for x := 0; x < Width; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / maxR
			if d < 0.58 {
				continue
			}
			render.Set(img, x, y, render.RGBA(4, 7, 11), (d-0.58)*0.26)
		}
	}
}

func sane(p geom.Vec2) bool {
	return math.Abs(p.X) < 1e5 && math.Abs(p.Y) < 1e5 && !math.IsNaN(p.X) && !math.IsNaN(p.Y)
}

func clamp(v int) int {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return v
}

func hash(x, y, z int) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*2246822519
	h = (h ^ (h >> 13)) * 1274126177
	return h ^ (h >> 16)
}
