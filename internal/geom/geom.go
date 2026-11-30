// Package geom contains the small numerical kernel used by the tracker.
// It deliberately depends only on the Go standard library.
package geom

import (
	"errors"
	"math"
)

// Vec2 is a point or vector in two dimensions.
type Vec2 struct {
	X, Y float64
}

// Vec3 is a point or vector in three dimensions.
type Vec3 struct {
	X, Y, Z float64
}

// Mat3 is a row-major 3 by 3 matrix.
type Mat3 [3][3]float64

// Identity3 returns the identity matrix.
func Identity3() Mat3 {
	return Mat3{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
}

// Mul multiplies two 3 by 3 matrices.
func (a Mat3) Mul(b Mat3) Mat3 {
	var out Mat3
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			for k := 0; k < 3; k++ {
				out[r][c] += a[r][k] * b[k][c]
			}
		}
	}
	return out
}

// MulVec applies a projective transform to v.
func (m Mat3) MulVec(v Vec2) Vec2 {
	x := m[0][0]*v.X + m[0][1]*v.Y + m[0][2]
	y := m[1][0]*v.X + m[1][1]*v.Y + m[1][2]
	w := m[2][0]*v.X + m[2][1]*v.Y + m[2][2]
	if math.Abs(w) < 1e-15 {
		return Vec2{X: math.Inf(1), Y: math.Inf(1)}
	}
	return Vec2{X: x / w, Y: y / w}
}

// MulVec3 applies a projective matrix to a 3-vector.
func (m Mat3) MulVec3(v Vec3) Vec3 {
	return Vec3{
		X: m[0][0]*v.X + m[0][1]*v.Y + m[0][2]*v.Z,
		Y: m[1][0]*v.X + m[1][1]*v.Y + m[1][2]*v.Z,
		Z: m[2][0]*v.X + m[2][1]*v.Y + m[2][2]*v.Z,
	}
}

// Scale returns a copy of m multiplied by s.
func (m Mat3) Scale(s float64) Mat3 {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			m[r][c] *= s
		}
	}
	return m
}

// Normalize fixes the homogeneous scale so m[2][2] is one when possible.
func (m Mat3) Normalize() Mat3 {
	if math.Abs(m[2][2]) > 1e-15 {
		return m.Scale(1 / m[2][2])
	}
	n := math.Sqrt(m.Frobenius2())
	if n > 1e-15 {
		return m.Scale(1 / n)
	}
	return m
}

// Frobenius2 is the squared Frobenius norm.
func (m Mat3) Frobenius2() float64 {
	var sum float64
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			sum += m[r][c] * m[r][c]
		}
	}
	return sum
}

// Inverse returns the inverse of m.
func (m Mat3) Inverse() (Mat3, error) {
	det := m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) -
		m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
		m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
	if math.Abs(det) < 1e-14 {
		return Mat3{}, errors.New("singular matrix")
	}
	inv := Mat3{
		{m[1][1]*m[2][2] - m[1][2]*m[2][1], m[0][2]*m[2][1] - m[0][1]*m[2][2], m[0][1]*m[1][2] - m[0][2]*m[1][1]},
		{m[1][2]*m[2][0] - m[1][0]*m[2][2], m[0][0]*m[2][2] - m[0][2]*m[2][0], m[0][2]*m[1][0] - m[0][0]*m[1][2]},
		{m[1][0]*m[2][1] - m[1][1]*m[2][0], m[0][1]*m[2][0] - m[0][0]*m[2][1], m[0][0]*m[1][1] - m[0][1]*m[1][0]},
	}
	return inv.Scale(1 / det), nil
}

// Add returns the element-wise sum of a and b.
func Add(a, b Mat3) Mat3 {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			a[r][c] += b[r][c]
		}
	}
	return a
}

// Sub returns the element-wise difference a-b.
func Sub(a, b Mat3) Mat3 {
	for r := 0; r < 3; r++ {
		for c := 0; c < 3; c++ {
			a[r][c] -= b[r][c]
		}
	}
	return a
}

// Dot is the dot product of two vectors.
func Dot(a, b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }

// Cross is the cross product of two vectors.
func Cross(a, b Vec3) Vec3 {
	return Vec3{
		X: a.Y*b.Z - a.Z*b.Y,
		Y: a.Z*b.X - a.X*b.Z,
		Z: a.X*b.Y - a.Y*b.X,
	}
}

// Norm returns the Euclidean length of v.
func (v Vec3) Norm() float64 { return math.Sqrt(Dot(v, v)) }

// Scale returns v multiplied by s.
func (v Vec3) Scale(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }

// Add returns v plus other.
func (v Vec3) Add(other Vec3) Vec3 {
	return Vec3{v.X + other.X, v.Y + other.Y, v.Z + other.Z}
}

// Sub returns v minus other.
func (v Vec3) Sub(other Vec3) Vec3 {
	return Vec3{v.X - other.X, v.Y - other.Y, v.Z - other.Z}
}

// Distance returns the distance between two image points.
func Distance(a, b Vec2) float64 { return math.Hypot(a.X-b.X, a.Y-b.Y) }
