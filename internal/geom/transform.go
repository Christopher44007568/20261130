package geom

import "math"

// RigidTransform is a 4-degree-of-freedom rigid transform:
// a rotation about the vertical Z axis (yaw) followed by a 3D translation.
//
// Roll and pitch are intentionally excluded. Applying this transform can
// never tilt a horizontal floor or bend a straight pipe:
//   - the Z axis is invariant, so every horizontal plane stays horizontal;
//   - it is a member of SE(3), so all distances and angles are preserved.
type RigidTransform struct {
	Yaw float64 // radians, rotation about Z
	T   Vec3    // translation applied after rotation
}

// Identity returns the zero transform.
func Identity() RigidTransform { return RigidTransform{} }

// Apply maps p into the target frame: Rz(yaw)*p + T.
func (x RigidTransform) Apply(p Vec3) Vec3 {
	c, s := math.Cos(x.Yaw), math.Sin(x.Yaw)
	return Vec3{
		X: c*p.X - s*p.Y + x.T.X,
		Y: s*p.X + c*p.Y + x.T.Y,
		Z: p.Z + x.T.Z,
	}
}

// ApplyVec maps a direction vector (translation ignored).
func (x RigidTransform) ApplyVec(v Vec3) Vec3 {
	c, s := math.Cos(x.Yaw), math.Sin(x.Yaw)
	return Vec3{X: c*v.X - s*v.Y, Y: s*v.X + c*v.Y, Z: v.Z}
}

// Compose returns the transform equivalent to applying x then y.
func (x RigidTransform) Compose(y RigidTransform) RigidTransform {
	return RigidTransform{
		Yaw: x.Yaw + y.Yaw,
		T:   x.Apply(y.T),
	}
}

// Invert returns the inverse transform.
func (x RigidTransform) Invert() RigidTransform {
	neg := RigidTransform{Yaw: -x.Yaw}
	return RigidTransform{Yaw: -x.Yaw, T: neg.ApplyVec(x.T).Scale(-1)}
}

// Delta applies a small world-frame parameter update
// (dyaw, dtx, dty, dtz): the translation increment is added directly in
// the target frame, matching the ICP Jacobian convention.
func (x RigidTransform) Delta(p [4]float64) RigidTransform {
	return RigidTransform{
		Yaw: x.Yaw + p[0],
		T:   x.T.Add(Vec3{X: p[1], Y: p[2], Z: p[3]}),
	}
}

// Params returns the 4 DOF parameter vector.
func (x RigidTransform) Params() [4]float64 {
	return [4]float64{x.Yaw, x.T.X, x.T.Y, x.T.Z}
}
