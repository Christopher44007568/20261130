// Package camera converts planar homographies to a metric camera and
// projects the virtual three-dimensional foreground.
package camera

import (
	"errors"
	"math"

	"tracker/internal/geom"
)

// Intrinsics is a pinhole camera with square pixels and no distortion.
type Intrinsics struct {
	FX, FY float64
	CX, CY float64
}

// DefaultIntrinsics is a 50 mm equivalent lens for the 640x480 demo.
func DefaultIntrinsics() Intrinsics {
	return Intrinsics{FX: 820, FY: 820, CX: 319.5, CY: 239.5}
}

// Pose is the world-to-camera transform and lens used for the virtual camera.
// A plane point P maps to K*(R*P+t).
type Pose struct {
	K geom.Mat3
	R geom.Mat3
	T geom.Vec3
}

// IntrinsicsMatrix returns K.
func (in Intrinsics) Matrix() geom.Mat3 {
	return geom.Mat3{
		{in.FX, 0, in.CX},
		{0, in.FY, in.CY},
		{0, 0, 1},
	}
}

// FromHomography decomposes a plane-to-image homography. The world plane is
// z=0, with the camera on the negative-z side looking toward positive z.
func FromHomography(h geom.Mat3, in Intrinsics) (Pose, error) {
	k := in.Matrix()
	kInv, err := k.Inverse()
	if err != nil {
		return Pose{}, err
	}
	hn := kInv.Mul(h)
	n1 := math.Sqrt(hn[0][0]*hn[0][0] + hn[1][0]*hn[1][0] + hn[2][0]*hn[2][0])
	n2 := math.Sqrt(hn[0][1]*hn[0][1] + hn[1][1]*hn[1][1] + hn[2][1]*hn[2][1])
	if n1 < 1e-12 || n2 < 1e-12 {
		return Pose{}, errors.New("degenerate homography")
	}
	s := 2 / (n1 + n2)
	r1 := geom.Vec3{X: hn[0][0] * s, Y: hn[1][0] * s, Z: hn[2][0] * s}
	r2 := geom.Vec3{X: hn[0][1] * s, Y: hn[1][1] * s, Z: hn[2][1] * s}
	t := geom.Vec3{X: hn[0][2] * s, Y: hn[1][2] * s, Z: hn[2][2] * s}
	if t.Z < 0 {
		r1 = r1.Scale(-1)
		r2 = r2.Scale(-1)
		t = t.Scale(-1)
	}

	// Gram-Schmidt removes small violations caused by noisy point centres.
	r1 = r1.Scale(1 / math.Max(r1.Norm(), 1e-12))
	r2 = r2.Sub(r1.Scale(geom.Dot(r1, r2)))
	r2 = r2.Scale(1 / math.Max(r2.Norm(), 1e-12))
	r3 := geom.Cross(r1, r2)
	r := geom.Mat3{
		{r1.X, r2.X, r3.X},
		{r1.Y, r2.Y, r3.Y},
		{r1.Z, r2.Z, r3.Z},
	}
	return Pose{K: k, R: r, T: t}, nil
}

// Project maps a world point to image coordinates and camera depth.
func (p Pose) Project(w geom.Vec3) (geom.Vec2, float64) {
	c := geom.Vec3{
		X: p.R[0][0]*w.X + p.R[0][1]*w.Y + p.R[0][2]*w.Z + p.T.X,
		Y: p.R[1][0]*w.X + p.R[1][1]*w.Y + p.R[1][2]*w.Z + p.T.Y,
		Z: p.R[2][0]*w.X + p.R[2][1]*w.Y + p.R[2][2]*w.Z + p.T.Z,
	}
	if c.Z <= 0 {
		return geom.Vec2{X: math.Inf(1), Y: math.Inf(1)}, c.Z
	}
	return geom.Vec2{
		X: p.K[0][0]*c.X/c.Z + p.K[0][2],
		Y: p.K[1][1]*c.Y/c.Z + p.K[1][2],
	}, c.Z
}

// LookAt builds a world-to-camera pose. The camera looks down its local +z
// axis, with +x to the right and +y down in the image.
func LookAt(eye, target, up geom.Vec3, in Intrinsics) Pose {
	f := target.Sub(eye)
	f = f.Scale(1 / math.Max(f.Norm(), 1e-12))
	right := geom.Cross(f, up)
	right = right.Scale(1 / math.Max(right.Norm(), 1e-12))
	down := geom.Cross(f, right)
	down = down.Scale(1 / math.Max(down.Norm(), 1e-12))
	r := geom.Mat3{
		{right.X, right.Y, right.Z},
		{down.X, down.Y, down.Z},
		{f.X, f.Y, f.Z},
	}
	t := geom.Vec3{
		X: -(r[0][0]*eye.X + r[0][1]*eye.Y + r[0][2]*eye.Z),
		Y: -(r[1][0]*eye.X + r[1][1]*eye.Y + r[1][2]*eye.Z),
		Z: -(r[2][0]*eye.X + r[2][1]*eye.Y + r[2][2]*eye.Z),
	}
	return Pose{K: in.Matrix(), R: r, T: t}
}

// PlaneOrigin returns the world-plane location that projects to pixel p.
func (p Pose) PlaneOrigin(px geom.Vec2) (geom.Vec3, bool) {
	kInv, err := p.K.Inverse()
	if err != nil {
		return geom.Vec3{}, false
	}
	ray := kInv.MulVec3(geom.Vec3{X: px.X, Y: px.Y, Z: 1})
	rInv, err := p.R.Inverse()
	if err != nil {
		return geom.Vec3{}, false
	}
	dir := rInv.MulVec3(ray)
	center := geom.Vec3{
		X: -(rInv[0][0]*p.T.X + rInv[0][1]*p.T.Y + rInv[0][2]*p.T.Z),
		Y: -(rInv[1][0]*p.T.X + rInv[1][1]*p.T.Y + rInv[1][2]*p.T.Z),
		Z: -(rInv[2][0]*p.T.X + rInv[2][1]*p.T.Y + rInv[2][2]*p.T.Z),
	}
	if math.Abs(dir.Z) < 1e-12 {
		return geom.Vec3{}, false
	}
	s := -center.Z / dir.Z
	if s <= 0 {
		return geom.Vec3{}, false
	}
	return center.Add(dir.Scale(s)), true
}
