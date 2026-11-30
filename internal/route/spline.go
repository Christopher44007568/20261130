package route

import "math"

// Spline is a closed, uniform Catmull-Rom curve. Uniform parameterization is
// sufficient here because Track converts it to arc length before sampling.
type Spline struct {
	points []Vec3
	closed bool
}

func NewSpline(points []Vec3, closed bool) *Spline {
	cp := make([]Vec3, len(points))
	copy(cp, points)
	return &Spline{points: cp, closed: closed}
}

func (s *Spline) segmentCount() int {
	if s.closed {
		return len(s.points)
	}
	return len(s.points) - 1
}

func (s *Spline) pointAt(i int) Vec3 {
	n := len(s.points)
	if s.closed {
		i = (i%n + n) % n
	} else {
		i = int(clamp(float64(i), 0, float64(n-1)))
	}
	return s.points[i]
}

// At evaluates the spline at normalized parameter u. The point and its
// derivative use the same parameterization, which keeps the heading stable.
func (s *Spline) At(u float64) Vec3 {
	if u < 0 {
		if s.closed {
			u -= math.Floor(u)
		} else {
			u = 0
		}
	}
	if u >= 1 {
		if s.closed {
			u -= math.Floor(u)
		} else {
			u = 1
		}
	}

	scaled := u * float64(s.segmentCount())
	i := int(math.Floor(scaled))
	if i >= s.segmentCount() {
		i = s.segmentCount() - 1
	}
	t := scaled - float64(i)

	p0 := s.pointAt(i - 1)
	p1 := s.pointAt(i)
	p2 := s.pointAt(i + 1)
	p3 := s.pointAt(i + 2)
	t2, t3 := t*t, t*t*t

	return V(
		0.5*((2*p1.X)+(-p0.X+p2.X)*t+(2*p0.X-5*p1.X+4*p2.X-p3.X)*t2+(-p0.X+3*p1.X-3*p2.X+p3.X)*t3),
		0.5*((2*p1.Y)+(-p0.Y+p2.Y)*t+(2*p0.Y-5*p1.Y+4*p2.Y-p3.Y)*t2+(-p0.Y+3*p1.Y-3*p2.Y+p3.Y)*t3),
		0.5*((2*p1.Z)+(-p0.Z+p2.Z)*t+(2*p0.Z-5*p1.Z+4*p2.Z-p3.Z)*t2+(-p0.Z+3*p1.Z-3*p2.Z+p3.Z)*t3),
	)
}

// Derivative is the analytic first derivative of At, not a forward difference.
func (s *Spline) Derivative(u float64) Vec3 {
	if u < 0 {
		if s.closed {
			u -= math.Floor(u)
		} else {
			u = 0
		}
	}
	if u >= 1 {
		if s.closed {
			u -= math.Floor(u)
		} else {
			u = 1
		}
	}

	scaled := u * float64(s.segmentCount())
	i := int(math.Floor(scaled))
	if i >= s.segmentCount() {
		i = s.segmentCount() - 1
	}
	t := scaled - float64(i)

	p0 := s.pointAt(i - 1)
	p1 := s.pointAt(i)
	p2 := s.pointAt(i + 1)
	p3 := s.pointAt(i + 2)
	t2 := t * t

	scale := float64(s.segmentCount())
	return V(
		0.5*((-p0.X+p2.X)+2*(2*p0.X-5*p1.X+4*p2.X-p3.X)*t+3*(-p0.X+3*p1.X-3*p2.X+p3.X)*t2),
		0.5*((-p0.Y+p2.Y)+2*(2*p0.Y-5*p1.Y+4*p2.Y-p3.Y)*t+3*(-p0.Y+3*p1.Y-3*p2.Y+p3.Y)*t2),
		0.5*((-p0.Z+p2.Z)+2*(2*p0.Z-5*p1.Z+4*p2.Z-p3.Z)*t+3*(-p0.Z+3*p1.Z-3*p2.Z+p3.Z)*t2),
	).Mul(scale)
}
