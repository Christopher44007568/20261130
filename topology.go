package main

import (
	"fmt"
	"math"
	"sort"
)

type edgeKey struct {
	A int
	B int
}

func makeEdge(a, b int) edgeKey {
	if a > b {
		a, b = b, a
	}
	return edgeKey{A: a, B: b}
}

type directedEdge struct {
	From int
	To   int
}

type Component struct {
	ID                 string  `json:"id"`
	FaceCount          int     `json:"face_count"`
	FaceIndices        []int   `json:"-"`
	Bounds             Bounds  `json:"bounds"`
	Centroid           Vec3    `json:"centroid"`
	GapToMain          float64 `json:"gap_to_main"`
	IsMain             bool    `json:"is_main"`
	MisplacedCandidate bool    `json:"misplaced_candidate"`
	Quarantined        bool    `json:"quarantined"`
}

type Boundary struct {
	ID               string  `json:"id"`
	Kind             string  `json:"kind"`
	Vertices         []int   `json:"vertices"`
	Perimeter        float64 `json:"perimeter"`
	ProjectedArea    float64 `json:"projected_area"`
	FoldAmplitude    float64 `json:"fold_amplitude"`
	Center           Vec3    `json:"center"`
	Normal           Vec3    `json:"normal"`
	IncidentNormal   Vec3    `json:"incident_normal"`
	OrientationScore float64 `json:"orientation_score"`
	Repairable       bool    `json:"repairable"`
}

func edgeFaces(faces []Face) map[edgeKey][]int {
	edges := make(map[edgeKey][]int, len(faces)*3)
	for fi, f := range faces {
		for i := 0; i < 3; i++ {
			k := makeEdge(f.V[i], f.V[(i+1)%3])
			edges[k] = append(edges[k], fi)
		}
	}
	return edges
}

func FindComponents(m *Mesh) []Component {
	edges := edgeFaces(m.Faces)
	parent := make([]int, len(m.Faces))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[rb] = ra
		}
	}
	for _, incident := range edges {
		for i := 1; i < len(incident); i++ {
			union(incident[0], incident[i])
		}
	}
	groups := make(map[int][]int)
	for fi := range m.Faces {
		root := find(fi)
		groups[root] = append(groups[root], fi)
	}
	raw := make([][]int, 0, len(groups))
	for _, indices := range groups {
		raw = append(raw, indices)
	}
	sort.Slice(raw, func(i, j int) bool {
		if len(raw[i]) != len(raw[j]) {
			return len(raw[i]) > len(raw[j])
		}
		return raw[i][0] < raw[j][0]
	})

	mainVertices := uniqueFaceVertices(raw[0], m.Faces)
	mainSet := make(map[int]bool, len(mainVertices))
	for _, vi := range mainVertices {
		mainSet[vi] = true
	}
	diag := m.Bounds().Diagonal()
	median := m.MedianEdgeLength()
	minGap := math.Max(median*3, diag*0.02)
	components := make([]Component, 0, len(raw))
	for i, indices := range raw {
		verts := uniqueFaceVertices(indices, m.Faces)
		b, centroid := vertexBounds(m.Vertices, verts)
		comp := Component{
			ID:          fmt.Sprintf("C%02d", i+1),
			FaceCount:   len(indices),
			FaceIndices: indices,
			Bounds:      b,
			Centroid:    centroid,
			IsMain:      i == 0,
		}
		if i > 0 {
			comp.GapToMain = nearestGap(m.Vertices, verts, mainSet)
			comp.MisplacedCandidate = len(indices) <= len(raw[0])/20 && comp.GapToMain > minGap
			comp.Quarantined = comp.MisplacedCandidate
		}
		components = append(components, comp)
	}
	return components
}

func uniqueFaceVertices(faces []int, all []Face) []int {
	seen := make(map[int]bool)
	out := make([]int, 0, len(faces)*3)
	for _, fi := range faces {
		for _, vi := range all[fi].V {
			if !seen[vi] {
				seen[vi] = true
				out = append(out, vi)
			}
		}
	}
	sort.Ints(out)
	return out
}

func vertexBounds(vertices []Vec3, indices []int) (Bounds, Vec3) {
	if len(indices) == 0 {
		return Bounds{}, Vec3{}
	}
	first := vertices[indices[0]]
	b := Bounds{Min: first, Max: first}
	sum := Vec3{}
	for _, vi := range indices {
		v := vertices[vi]
		sum = sum.Add(v)
		b.Min.X = math.Min(b.Min.X, v.X)
		b.Min.Y = math.Min(b.Min.Y, v.Y)
		b.Min.Z = math.Min(b.Min.Z, v.Z)
		b.Max.X = math.Max(b.Max.X, v.X)
		b.Max.Y = math.Max(b.Max.Y, v.Y)
		b.Max.Z = math.Max(b.Max.Z, v.Z)
	}
	return b, sum.Mul(1 / float64(len(indices)))
}

func nearestGap(vertices []Vec3, query []int, mainSet map[int]bool) float64 {
	main := make([]int, 0, len(mainSet))
	for vi := range mainSet {
		main = append(main, vi)
	}
	if len(main) == 0 || len(query) == 0 {
		return 0
	}
	if len(main)*len(query) > 6000000 {
		step := int(math.Ceil(math.Sqrt(float64(len(main)*len(query)) / 6000000)))
		query = downsampleInts(query, step)
		main = downsampleInts(main, step)
	}
	best := math.Inf(1)
	for _, qi := range query {
		q := vertices[qi]
		for _, mi := range main {
			if d := q.Distance(vertices[mi]); d < best {
				best = d
			}
		}
	}
	return best
}

func downsampleInts(v []int, step int) []int {
	if step <= 1 {
		return v
	}
	out := make([]int, 0, (len(v)+step-1)/step)
	for i := 0; i < len(v); i += step {
		out = append(out, v[i])
	}
	return out
}

func FindBoundaries(m *Mesh, faceIndices []int) []Boundary {
	edges := edgeFaces(m.Faces)
	boundary := make(map[edgeKey]bool)
	for _, fi := range faceIndices {
		f := m.Faces[fi]
		for i := 0; i < 3; i++ {
			k := makeEdge(f.V[i], f.V[(i+1)%3])
			if len(edges[k]) == 1 {
				boundary[k] = true
			}
		}
	}
	outgoing := make(map[int][]directedEdge)
	for _, fi := range faceIndices {
		f := m.Faces[fi]
		for i := 0; i < 3; i++ {
			a, b := f.V[i], f.V[(i+1)%3]
			if boundary[makeEdge(a, b)] {
				outgoing[a] = append(outgoing[a], directedEdge{From: a, To: b})
			}
		}
	}
	used := make(map[directedEdge]bool)
	bounds := m.Bounds()
	median := m.MedianEdgeLength()
	loops := make([][]int, 0)
	for _, fi := range faceIndices {
		f := m.Faces[fi]
		for i := 0; i < 3; i++ {
			se := directedEdge{From: f.V[i], To: f.V[(i+1)%3]}
			if !boundary[makeEdge(se.From, se.To)] || used[se] {
				continue
			}
			loop, ok := walkLoop(se, outgoing, used)
			if ok && len(loop) >= 3 {
				loops = append(loops, loop)
			}
		}
	}
	sort.Slice(loops, func(i, j int) bool {
		return loopPerimeter(m.Vertices, loops[i]) > loopPerimeter(m.Vertices, loops[j])
	})
	result := make([]Boundary, 0, len(loops))
	for _, loop := range loops {
		b := analyzeBoundary(m, loop, boundary, edges, bounds)
		if b.Perimeter < median*1.5 {
			continue
		}
		if loopOnBoundsPlane(m.Vertices, loop, bounds, median*0.15) {
			b.Kind = "open_boundary"
			b.Repairable = false
		} else {
			b.Kind = "hole"
			b.Repairable = true
		}
		b.ID = fmt.Sprintf("H%02d", len(result)+1)
		result = append(result, b)
	}
	return result
}

func walkLoop(start directedEdge, outgoing map[int][]directedEdge, used map[directedEdge]bool) ([]int, bool) {
	loop := []int{start.From}
	cur := start
	for steps := 0; steps < 100000; steps++ {
		if used[cur] {
			return nil, false
		}
		used[cur] = true
		loop = append(loop, cur.To)
		if cur.To == start.From {
			loop = loop[:len(loop)-1]
			return loop, true
		}
		next, ok := chooseNext(cur.To, outgoing, used)
		if !ok {
			return nil, false
		}
		cur = next
	}
	return nil, false
}

func chooseNext(at int, outgoing map[int][]directedEdge, used map[directedEdge]bool) (directedEdge, bool) {
	for _, e := range outgoing[at] {
		if !used[e] {
			return e, true
		}
	}
	return directedEdge{}, false
}

func loopPerimeter(vertices []Vec3, loop []int) float64 {
	var perimeter float64
	for i, a := range loop {
		b := loop[(i+1)%len(loop)]
		perimeter += vertices[a].Distance(vertices[b])
	}
	return perimeter
}

func analyzeBoundary(m *Mesh, loop []int, boundary map[edgeKey]bool, edges map[edgeKey][]int, bounds Bounds) Boundary {
	b := Boundary{Vertices: loop, Perimeter: loopPerimeter(m.Vertices, loop)}
	center := Vec3{}
	for _, vi := range loop {
		center = center.Add(m.Vertices[vi])
	}
	center = center.Mul(1 / float64(len(loop)))
	b.Center = center
	var normalSum Vec3
	for i, a := range loop {
		c := loop[(i+1)%len(loop)]
		normalSum = normalSum.Add(m.Vertices[a].Sub(center).Cross(m.Vertices[c].Sub(center)))
	}
	b.ProjectedArea = normalSum.Length() * 0.5
	b.Normal = normalSum.Normalized()
	var incident Vec3
	for i, a := range loop {
		c := loop[(i+1)%len(loop)]
		for _, fi := range edges[makeEdge(a, c)] {
			f := m.Faces[fi]
			n := faceNormal(m.Vertices[f.V[0]], m.Vertices[f.V[1]], m.Vertices[f.V[2]])
			incident = incident.Add(n)
		}
	}
	b.IncidentNormal = incident.Normalized()
	b.OrientationScore = b.Normal.Dot(b.IncidentNormal)
	var sumSq float64
	for _, vi := range loop {
		dev := math.Abs(m.Vertices[vi].Sub(center).Dot(b.Normal))
		sumSq += dev * dev
	}
	b.FoldAmplitude = math.Sqrt(sumSq / float64(len(loop)))
	return b
}

func loopOnBoundsPlane(vertices []Vec3, loop []int, b Bounds, tol float64) bool {
	onMin := [3]int{}
	onMax := [3]int{}
	for _, vi := range loop {
		v := vertices[vi]
		if math.Abs(v.X-b.Min.X) <= tol {
			onMin[0]++
		}
		if math.Abs(v.Y-b.Min.Y) <= tol {
			onMin[1]++
		}
		if math.Abs(v.Z-b.Min.Z) <= tol {
			onMin[2]++
		}
		if math.Abs(v.X-b.Max.X) <= tol {
			onMax[0]++
		}
		if math.Abs(v.Y-b.Max.Y) <= tol {
			onMax[1]++
		}
		if math.Abs(v.Z-b.Max.Z) <= tol {
			onMax[2]++
		}
	}
	limit := int(math.Ceil(float64(len(loop)) * 0.8))
	for i := 0; i < 3; i++ {
		if onMin[i] >= limit || onMax[i] >= limit {
			return true
		}
	}
	return false
}
