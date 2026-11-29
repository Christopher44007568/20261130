package main

import (
	"math"
)

// generateDemoMesh creates a small drapery-like scan when no OBJ is supplied.
// It intentionally contains two missing patches and one detached fragment.
func generateDemoMesh() *Mesh {
	const cols = 64
	const rows = 56
	m := &Mesh{}
	for r := 0; r < rows; r++ {
		z := -1.06 + 2.12*float64(r)/float64(rows-1)
		waist := 0.84 + 0.13*math.Abs(z)
		for c := 0; c < cols; c++ {
			theta := 2 * math.Pi * float64(c) / cols
			fold := 1 + 0.052*math.Sin(6*theta+0.55*z) +
				0.024*math.Sin(11*theta-1.6*z)
			rx := 0.66 * waist * fold
			ry := 0.44 * waist * fold
			m.Vertices = append(m.Vertices, Vec3{
				X: rx * math.Cos(theta),
				Y: ry * math.Sin(theta),
				Z: z,
			})
		}
	}
	holes := map[[2]int]bool{}
	for r := 19; r <= 22; r++ {
		for c := 18; c <= 21; c++ {
			holes[[2]int{r, c}] = true
		}
	}
	for r := 37; r <= 39; r++ {
		for c := 42; c <= 46; c++ {
			holes[[2]int{r, c}] = true
		}
	}
	for r := 0; r < rows-1; r++ {
		for c := 0; c < cols; c++ {
			if holes[[2]int{r, c}] {
				continue
			}
			c2 := (c + 1) % cols
			a := r*cols + c
			b := r*cols + c2
			cc := (r+1)*cols + c2
			d := (r+1)*cols + c
			m.Faces = append(m.Faces,
				Face{V: [3]int{a, d, b}, Group: "original_scan"},
				Face{V: [3]int{b, d, cc}, Group: "original_scan"})
		}
	}
	topCenter := len(m.Vertices)
	m.Vertices = append(m.Vertices, Vec3{0, 0, -1.06})
	bottomCenter := len(m.Vertices)
	m.Vertices = append(m.Vertices, Vec3{0, 0, 1.06})
	for c := 0; c < cols; c++ {
		c2 := (c + 1) % cols
		m.Faces = append(m.Faces,
			Face{V: [3]int{topCenter, c2, c}, Group: "original_scan"})
		base := (rows - 1) * cols
		m.Faces = append(m.Faces,
			Face{V: [3]int{bottomCenter, base + c, base + c2}, Group: "original_scan"})
	}
	appendDetachedFragment(m, len(m.Vertices))
	return m
}

func appendDetachedFragment(m *Mesh, start int) {
	const n = 6
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			x := 0.10 + 0.025*float64(c)
			z := -0.48 + 0.043*float64(r)
			y := -0.58 + 0.018*math.Sin(float64(c)*0.9+float64(r)*0.4)
			m.Vertices = append(m.Vertices, Vec3{x, y, z})
		}
	}
	for r := 0; r < n-1; r++ {
		for c := 0; c < n-1; c++ {
			a := start + r*n + c
			b := a + 1
			d := a + n
			cc := d + 1
			m.Faces = append(m.Faces,
				Face{V: [3]int{a, b, d}, Group: "scan_misplaced_fragment"},
				Face{V: [3]int{b, cc, d}, Group: "scan_misplaced_fragment"})
		}
	}
}
