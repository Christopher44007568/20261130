package main

import "math"

// Node is a 2D mesh node in millimetres.
type Node struct{ X, Y float64 }

// Element is a 3-node constant-strain triangle (CST).
type Element [3]int

// Mesh holds geometry plus boundary conditions.
// Fixed contains constrained DOF indices (2*node = ux, 2*node+1 = uy).
type Mesh struct {
	Nodes []Node
	Elems []Element
	Fixed map[int]bool
	Loads map[int]float64
}

// beamMesh builds a cantilever: rectangle L x H, left edge clamped,
// total downward load P distributed over the right-edge nodes.
func beamMesh(L, H float64, nx, ny int, P float64) *Mesh {
	nodes := make([]Node, 0, (nx+1)*(ny+1))
	for j := 0; j <= ny; j++ {
		for i := 0; i <= nx; i++ {
			nodes = append(nodes, Node{
				X: L * float64(i) / float64(nx),
				Y: H * float64(j) / float64(ny),
			})
		}
	}
	idx := func(i, j int) int { return j*(nx+1) + i }
	elems := make([]Element, 0, nx*ny*2)
	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			n00, n10 := idx(i, j), idx(i+1, j)
			n01, n11 := idx(i, j+1), idx(i+1, j+1)
			if (i+j)%2 == 0 {
				elems = append(elems, Element{n00, n10, n11}, Element{n00, n11, n01})
			} else {
				// Alternating diagonal reduces CST directional bias.
				elems = append(elems, Element{n00, n10, n01}, Element{n10, n11, n01})
			}
		}
	}
	fixed := make(map[int]bool)
	for j := 0; j <= ny; j++ {
		n := idx(0, j)
		fixed[2*n], fixed[2*n+1] = true, true
	}
	loads := make(map[int]float64)
	for j := 0; j <= ny; j++ {
		loads[2*idx(nx, j)+1] = -P / float64(ny+1)
	}
	return &Mesh{Nodes: nodes, Elems: elems, Fixed: fixed, Loads: loads}
}

// Result is the solved FEA output.
type Result struct {
	U       []float64 // displacement per DOF (mm)
	ElemVM  []float64 // von Mises stress per element (MPa)
	NodalVM []float64 // area-weighted nodal von Mises (MPa)
	MaxDisp float64
}

// solve runs plane-stress CST analysis. E in MPa, t = thickness (mm).
func solve(m *Mesh, E, nu, t float64) *Result {
	ndof := 2 * len(m.Nodes)
	K := newSparse(ndof)
	F := make([]float64, ndof)
	for dof, v := range m.Loads {
		F[dof] += v
	}

	c := E / (1 - nu*nu)
	D := [3][3]float64{
		{c, c * nu, 0},
		{c * nu, c, 0},
		{0, 0, c * (1 - nu) / 2},
	}

	var Bs [][3][6]float64 // B matrix per element, reused for stress recovery
	for _, e := range m.Elems {
		var x, y [3]float64
		for k := 0; k < 3; k++ {
			x[k], y[k] = m.Nodes[e[k]].X, m.Nodes[e[k]].Y
		}
		b := [3]float64{y[1] - y[2], y[2] - y[0], y[0] - y[1]}
		cc := [3]float64{x[2] - x[1], x[0] - x[2], x[1] - x[0]}
		twoA := x[0]*b[0] + x[1]*b[1] + x[2]*b[2]
		A := math.Abs(twoA) / 2
		var B [3][6]float64
		for k := 0; k < 3; k++ {
			B[0][2*k] = b[k] / twoA
			B[1][2*k+1] = cc[k] / twoA
			B[2][2*k] = cc[k] / twoA
			B[2][2*k+1] = b[k] / twoA
		}
		Bs = append(Bs, B)
		// ke = t*A * B^T D B
		var DB [3][6]float64
		for r := 0; r < 3; r++ {
			for col := 0; col < 6; col++ {
				DB[r][col] = D[r][0]*B[0][col] + D[r][1]*B[1][col] + D[r][2]*B[2][col]
			}
		}
		var ke [6][6]float64
		for r := 0; r < 6; r++ {
			for col := 0; col < 6; col++ {
				ke[r][col] = t * A * (B[0][r]*DB[0][col] + B[1][r]*DB[1][col] + B[2][r]*DB[2][col])
			}
		}
		dofs := [6]int{2 * e[0], 2*e[0] + 1, 2 * e[1], 2*e[1] + 1, 2 * e[2], 2*e[2] + 1}
		for r := 0; r < 6; r++ {
			for col := 0; col < 6; col++ {
				K.add(dofs[r], dofs[col], ke[r][col])
			}
		}
	}

	// Essential BCs: zero row/column, unit diagonal, zero rhs.
	for dof := range m.Fixed {
		K.fixRow(dof)
		F[dof] = 0
	}

	U := pcg(K, F)

	// Constrained supports must stay exactly at rest, even after scaling.
	for dof := range m.Fixed {
		U[dof] = 0
	}

	res := &Result{U: U, ElemVM: make([]float64, len(m.Elems))}
	for ei, e := range m.Elems {
		var ue [6]float64
		for k := 0; k < 3; k++ {
			ue[2*k], ue[2*k+1] = U[2*e[k]], U[2*e[k]+1]
		}
		B := Bs[ei]
		var eps [3]float64
		for r := 0; r < 3; r++ {
			for col := 0; col < 6; col++ {
				eps[r] += B[r][col] * ue[col]
			}
		}
		sx := D[0][0]*eps[0] + D[0][1]*eps[1]
		sy := D[1][0]*eps[0] + D[1][1]*eps[1]
		txy := D[2][2] * eps[2]
		res.ElemVM[ei] = math.Sqrt(sx*sx - sx*sy + sy*sy + 3*txy*txy)
	}

	// Nodal interpolation: area-weighted average of adjacent element stress.
	sum := make([]float64, len(m.Nodes))
	wgt := make([]float64, len(m.Nodes))
	for ei, e := range m.Elems {
		a := triArea(m.Nodes[e[0]], m.Nodes[e[1]], m.Nodes[e[2]])
		for k := 0; k < 3; k++ {
			sum[e[k]] += a * res.ElemVM[ei]
			wgt[e[k]] += a
		}
	}
	res.NodalVM = make([]float64, len(m.Nodes))
	for i := range sum {
		if wgt[i] > 0 {
			res.NodalVM[i] = sum[i] / wgt[i]
		}
	}
	for n := range m.Nodes {
		d := math.Hypot(U[2*n], U[2*n+1])
		if d > res.MaxDisp {
			res.MaxDisp = d
		}
	}
	return res
}

func triArea(a, b, c Node) float64 {
	return math.Abs((b.X-a.X)*(c.Y-a.Y)-(c.X-a.X)*(b.Y-a.Y)) / 2
}

// sparse is a row-map symmetric SPD matrix.
type sparse struct{ rows []map[int]float64 }

func newSparse(n int) *sparse {
	rows := make([]map[int]float64, n)
	for i := range rows {
		rows[i] = make(map[int]float64, 16)
	}
	return &sparse{rows}
}

func (s *sparse) add(r, c int, v float64) { s.rows[r][c] += v }

// fixRow applies a homogeneous essential BC at dof.
func (s *sparse) fixRow(dof int) {
	for c := range s.rows[dof] {
		if c != dof {
			delete(s.rows[c], dof)
		}
	}
	s.rows[dof] = map[int]float64{dof: 1}
}

func (s *sparse) mul(x, out []float64) {
	for i, row := range s.rows {
		sum := 0.0
		for c, v := range row {
			sum += v * x[c]
		}
		out[i] = sum
	}
}

// pcg solves A x = b by Jacobi-preconditioned conjugate gradients.
func pcg(A *sparse, b []float64) []float64 {
	n := len(b)
	x := make([]float64, n)
	r := make([]float64, n)
	z := make([]float64, n)
	p := make([]float64, n)
	Ap := make([]float64, n)
	diag := make([]float64, n)
	for i := 0; i < n; i++ {
		d := A.rows[i][i]
		if d == 0 {
			d = 1
		}
		diag[i] = d
		r[i], z[i], p[i] = b[i], b[i]/diag[i], b[i]/diag[i]
	}
	rz := dot(r, z)
	bnorm := math.Sqrt(dot(b, b))
	if bnorm == 0 {
		bnorm = 1
	}
	for iter := 0; iter < 20*n; iter++ {
		A.mul(p, Ap)
		alpha := rz / dot(p, Ap)
		for i := 0; i < n; i++ {
			x[i] += alpha * p[i]
			r[i] -= alpha * Ap[i]
			z[i] = r[i] / diag[i]
		}
		rzNew := dot(r, z)
		if math.Sqrt(dot(r, r))/bnorm < 1e-10 {
			break
		}
		beta := rzNew / rz
		for i := 0; i < n; i++ {
			p[i] = z[i] + beta*p[i]
		}
		rz = rzNew
	}
	return x
}

func dot(a, b []float64) float64 {
	s := 0.0
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}
