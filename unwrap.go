package main

import (
	"fmt"
	"math"
)

// Vec2 is a 2D point in the flattened UV plane.
type Vec2 struct{ X, Y float64 }

func (a Vec2) Add(b Vec2) Vec2      { return Vec2{a.X + b.X, a.Y + b.Y} }
func (a Vec2) Sub(b Vec2) Vec2      { return Vec2{a.X - b.X, a.Y - b.Y} }
func (a Vec2) Scale(s float64) Vec2 { return Vec2{a.X * s, a.Y * s} }
func (a Vec2) Len() float64         { return math.Hypot(a.X, a.Y) }

// FlatMap is the unfolded UV layout of the mesh, split into charts at
// the seam. Vertices on the seam column exist in both charts.
type FlatMap struct {
	Mesh     *Mesh
	SeamCol  int       // grid column where the sheet is cut
	Charts   int       // number of UV charts (2: left/right of seam)
	UV       [2][]Vec2 // per-chart UV position per mesh vertex
	Placed   [2][]bool // per-chart placement flags
	ChartGap float64   // layout gap inserted between charts
}

// Unwrap cuts the mesh along the seam column and flattens each chart
// isometrically by hinge-unfolding triangles (BFS from a root
// triangle), then lays the charts side by side with a gap.
func Unwrap(m *Mesh) *FlatMap {
	fm := &FlatMap{Mesh: m, SeamCol: m.NU / 2, Charts: 2, ChartGap: 2.0}
	for c := 0; c < 2; c++ {
		fm.UV[c] = make([]Vec2, len(m.Points))
		fm.Placed[c] = make([]bool, len(m.Points))
	}
	fm.unfoldChart(0, 0, fm.SeamCol)    // columns [0, seam]
	fm.unfoldChart(1, fm.SeamCol, m.NU) // columns [seam, NU]
	fm.layoutCharts()
	return fm
}

// unfoldChart flattens columns [i0, i1] of the grid. Triangles are
// rotated around shared edges into a common plane, so every triangle
// keeps its true 3D edge lengths: the map is isometric by construction.
func (fm *FlatMap) unfoldChart(chart, i0, i1 int) {
	m := fm.Mesh
	type tri struct{ a, b, c int }
	var tris []tri
	edgeAdj := map[[2]int][]int{} // edge -> triangle indices
	for i := i0; i < i1; i++ {
		for j := 0; j < m.NV; j++ {
			v00 := m.idx(i, j)
			v10 := m.idx(i+1, j)
			v01 := m.idx(i, j+1)
			v11 := m.idx(i+1, j+1)
			for _, t := range [2]tri{{v00, v10, v11}, {v00, v11, v01}} {
				id := len(tris)
				tris = append(tris, t)
				for _, e := range [3][2]int{{t.a, t.b}, {t.b, t.c}, {t.c, t.a}} {
					key := e
					if key[0] > key[1] {
						key[0], key[1] = key[1], key[0]
					}
					edgeAdj[key] = append(edgeAdj[key], id)
				}
			}
		}
	}

	dist := func(a, b int) float64 {
		return m.Points[a].Sub(m.Points[b]).Len()
	}
	// thirdVertex places c given placed a,b and true distances, choosing
	// the side of edge ab opposite to the reference point ref.
	thirdVertex := func(a2, b2 Vec2, dac, dbc float64, ref Vec2) Vec2 {
		d := a2.Sub(b2).Len()
		if d < 1e-12 {
			return a2
		}
		ex := b2.Sub(a2).Scale(1 / d)
		ey := Vec2{-ex.Y, ex.X}
		x := (dac*dac - dbc*dbc + d*d) / (2 * d)
		y2 := dac*dac - x*x
		if y2 < 0 {
			y2 = 0
		}
		y := math.Sqrt(y2)
		cand := a2.Add(ex.Scale(x)).Add(ey.Scale(y))
		// pick side opposite to ref relative to line ab
		sideC := ex.X*(cand.Y-a2.Y) - ex.Y*(cand.X-a2.X)
		sideR := ex.X*(ref.Y-a2.Y) - ex.Y*(ref.X-a2.X)
		if sideC*sideR > 0 {
			cand = a2.Add(ex.Scale(x)).Add(ey.Scale(-y))
		}
		return cand
	}

	// Root triangle: place its first vertex at origin, second on +x.
	done := make([]bool, len(tris))
	root := tris[0]
	fm.UV[chart][root.a] = Vec2{0, 0}
	fm.UV[chart][root.b] = Vec2{dist(root.a, root.b), 0}
	fm.UV[chart][root.c] = thirdVertex(
		fm.UV[chart][root.a], fm.UV[chart][root.b],
		dist(root.a, root.c), dist(root.b, root.c),
		fm.UV[chart][root.a].Add(Vec2{0, -1}),
	)
	for _, v := range []int{root.a, root.b, root.c} {
		fm.Placed[chart][v] = true
	}
	done[0] = true

	queue := []int{0}
	verts := func(t tri) [3]int { return [3]int{t.a, t.b, t.c} }
	for len(queue) > 0 {
		tid := queue[0]
		queue = queue[1:]
		t := tris[tid]
		tv := verts(t)
		for k := 0; k < 3; k++ {
			a, b := tv[k], tv[(k+1)%3]
			ref := tv[(k+2)%3]
			key := [2]int{a, b}
			if key[0] > key[1] {
				key[0], key[1] = key[1], key[0]
			}
			for _, nid := range edgeAdj[key] {
				if done[nid] {
					continue
				}
				done[nid] = true
				nt := tris[nid]
				var c int
				for _, v := range verts(nt) {
					if v != a && v != b {
						c = v
					}
				}
				if !fm.Placed[chart][c] {
					fm.UV[chart][c] = thirdVertex(
						fm.UV[chart][a], fm.UV[chart][b],
						dist(a, c), dist(b, c), fm.UV[chart][ref],
					)
					fm.Placed[chart][c] = true
				}
				queue = append(queue, nid)
			}
		}
	}
}

// layoutCharts normalizes each chart so its seam/bottom alignment
// matches, then places chart 1 to the right of chart 0 with a gap.
func (fm *FlatMap) layoutCharts() {
	m := fm.Mesh
	// Rotate/translate freedom is already fixed by deterministic roots,
	// but both charts start at their own origin. Align chart 1 so its
	// seam column matches chart 0's seam column in Y, offset in X.
	seam0 := fm.UV[0][m.idx(fm.SeamCol, 0)]
	seam1 := fm.UV[1][m.idx(fm.SeamCol, 0)]
	maxX0 := fm.chartMaxX(0)
	offset := Vec2{maxX0 + fm.ChartGap - seam1.X, seam0.Y - seam1.Y}
	for v := range fm.UV[1] {
		if fm.Placed[1][v] {
			fm.UV[1][v] = fm.UV[1][v].Add(offset)
		}
	}
}

func (fm *FlatMap) chartMaxX(chart int) float64 {
	max := math.Inf(-1)
	for v, p := range fm.UV[chart] {
		if fm.Placed[chart][v] && p.X > max {
			max = p.X
		}
	}
	return max
}

// ChartOf returns the chart index owning parameter u.
func (fm *FlatMap) ChartOf(u float64) int {
	seamU := float64(fm.SeamCol) / float64(fm.Mesh.NU)
	if u <= seamU {
		return 0
	}
	return 1
}

// MapPoint maps surface parameters (u,v) into the flattened UV plane
// by bilinear interpolation inside the owning chart's quad.
func (fm *FlatMap) MapPoint(u, v float64) Vec2 {
	m := fm.Mesh
	fu := u * float64(m.NU)
	fv := v * float64(m.NV)
	i := int(math.Floor(fu))
	j := int(math.Floor(fv))
	if i >= m.NU {
		i = m.NU - 1
	}
	if j >= m.NV {
		j = m.NV - 1
	}
	if i < 0 {
		i = 0
	}
	if j < 0 {
		j = 0
	}
	du := fu - float64(i)
	dv := fv - float64(j)
	chart := fm.ChartOf(u)
	// Clamp quad to chart so we never interpolate across the seam.
	if chart == 0 && i+1 > fm.SeamCol {
		i = fm.SeamCol - 1
		du = 1
	}
	if chart == 1 && i < fm.SeamCol {
		i = fm.SeamCol
		du = 0
	}
	p00 := fm.UV[chart][m.idx(i, j)]
	p10 := fm.UV[chart][m.idx(i+1, j)]
	p01 := fm.UV[chart][m.idx(i, j+1)]
	p11 := fm.UV[chart][m.idx(i+1, j+1)]
	top := p00.Add(p10.Sub(p00).Scale(du))
	bot := p01.Add(p11.Sub(p01).Scale(du))
	return top.Add(bot.Sub(top).Scale(dv))
}

// PrintStretchReport measures unfolding quality: relative edge-length
// error and angle distortion between 3D triangles and their UV images.
func PrintStretchReport(fm *FlatMap) {
	m := fm.Mesh
	maxLenErr, maxAngleErr := 0.0, 0.0
	angle := func(a, b, c Vec2) float64 {
		v1 := a.Sub(b)
		v2 := c.Sub(b)
		cos := (v1.X*v2.X + v1.Y*v2.Y) / (v1.Len() * v2.Len())
		return math.Acos(math.Max(-1, math.Min(1, cos)))
	}
	angle3 := func(a, b, c Vec3) float64 {
		v1 := a.Sub(b)
		v2 := c.Sub(b)
		cos := v1.Dot(v2) / (v1.Len() * v2.Len())
		return math.Acos(math.Max(-1, math.Min(1, cos)))
	}
	for chart := 0; chart < 2; chart++ {
		i0, i1 := 0, fm.SeamCol
		if chart == 1 {
			i0, i1 = fm.SeamCol, m.NU
		}
		for i := i0; i < i1; i++ {
			for j := 0; j < m.NV; j++ {
				quads := [][3][2]int{
					{{i, j}, {i + 1, j}, {i + 1, j + 1}},
					{{i, j}, {i + 1, j + 1}, {i, j + 1}},
				}
				for _, q := range quads {
					var p3 [3]Vec3
					var p2 [3]Vec2
					for k := 0; k < 3; k++ {
						p3[k] = m.At(q[k][0], q[k][1])
						p2[k] = fm.UV[chart][m.idx(q[k][0], q[k][1])]
					}
					for k := 0; k < 3; k++ {
						l3 := p3[k].Sub(p3[(k+1)%3]).Len()
						l2 := p2[k].Sub(p2[(k+1)%3]).Len()
						if e := math.Abs(l2-l3) / l3; e > maxLenErr {
							maxLenErr = e
						}
						a3 := angle3(p3[k], p3[(k+1)%3], p3[(k+2)%3])
						a2 := angle(p2[k], p2[(k+1)%3], p2[(k+2)%3])
						if e := math.Abs(a3 - a2); e > maxAngleErr {
							maxAngleErr = e
						}
					}
				}
			}
		}
	}
	fmt.Printf("[stretch] max edge-length error: %.3e, max angle distortion: %.3e rad\n",
		maxLenErr, maxAngleErr)
}

// Bounds returns the min/max of all placed UV vertices.
func (fm *FlatMap) Bounds() (min, max Vec2) {
	min = Vec2{math.Inf(1), math.Inf(1)}
	max = Vec2{math.Inf(-1), math.Inf(-1)}
	for c := 0; c < 2; c++ {
		for v, p := range fm.UV[c] {
			if !fm.Placed[c][v] {
				continue
			}
			min.X = math.Min(min.X, p.X)
			min.Y = math.Min(min.Y, p.Y)
			max.X = math.Max(max.X, p.X)
			max.Y = math.Max(max.Y, p.Y)
			_ = v
		}
	}
	return min, max
}
