package render

import (
	"math"

	"terrainviz/internal/dem"
)

// Point is a contour vertex in source-grid coordinates. Values may lie in
// [-1,W] or [-1,H] because extraction pads the DEM to close edge contours.
type Point struct {
	X, Y float64
}

// Contour is a closed polyline at a constant elevation.
type Contour struct {
	Level  float64
	Points []Point
	Length float64
}

// ContourLevels returns regular levels strictly above lo and up to hi.
func ContourLevels(lo, hi, interval float64) []float64 {
	if interval <= 0 || math.IsNaN(interval) || hi < lo {
		return nil
	}
	if hi == lo {
		return nil
	}
	eps := math.Max(interval*1e-9, 1e-12)
	first := math.Ceil((lo+eps)/interval) * interval
	levels := make([]float64, 0, int((hi-lo)/interval)+1)
	for level := first; level <= hi+eps; level += interval {
		levels = append(levels, level)
	}
	return levels
}

// ExtractContours builds topology-consistent marching-squares isolines. The
// DEM is padded on every side with a value below all contours, so boundary
// contours close outside the visible image and flat mesas produce loops rather
// than dangling segments. Every returned polyline is explicitly closed.
func ExtractContours(g *dem.Grid, levels []float64) []Contour {
	if g == nil || g.W < 2 || g.H < 2 || len(levels) == 0 {
		return nil
	}
	lo, _ := g.MinMax()
	border := lo - math.Max(1e-9, math.Abs(lo)*1e-9+1)
	pw, ph := g.W+2, g.H+2
	padded := make([]float64, pw*ph)
	for y := 0; y < ph; y++ {
		for x := 0; x < pw; x++ {
			switch {
			case x == 0 || y == 0 || x == pw-1 || y == ph-1:
				padded[y*pw+x] = border
			default:
				padded[y*pw+x] = g.At(x-1, y-1)
			}
		}
	}
	at := func(x, y int) float64 { return padded[y*pw+x] }

	var out []Contour
	for _, level := range levels {
		segments := make([]segment, 0, 64)
		for y := 0; y < ph-1; y++ {
			for x := 0; x < pw-1; x++ {
				segments = appendCellSegments(segments, at, x, y, level)
			}
		}
		for _, points := range stitchSegments(segments) {
			for i := range points {
				points[i].X--
				points[i].Y--
			}
			if len(points) > 1 && !samePoint(points[0], points[len(points)-1]) {
				points = append(points, points[0])
			}
			if len(points) < 3 {
				continue
			}
			out = append(out, Contour{
				Level:  level,
				Points: points,
				Length: polylineLength(points),
			})
		}
	}
	return out
}

type segment struct {
	a, b Point
}

type edgeFunc func(x, y int) float64

func appendCellSegments(dst []segment, at edgeFunc, x, y int, level float64) []segment {
	v0 := at(x, y)     // bottom-left
	v1 := at(x+1, y)   // bottom-right
	v2 := at(x+1, y+1) // top-right
	v3 := at(x, y+1)   // top-left
	code := 0
	if v0 >= level {
		code |= 1
	}
	if v1 >= level {
		code |= 2
	}
	if v2 >= level {
		code |= 4
	}
	if v3 >= level {
		code |= 8
	}
	if code == 0 || code == 15 {
		return dst
	}
	p0 := pointOnEdge(at, x, y, 0, level)
	p1 := pointOnEdge(at, x, y, 1, level)
	p2 := pointOnEdge(at, x, y, 2, level)
	p3 := pointOnEdge(at, x, y, 3, level)
	add := func(a, b Point) { dst = append(dst, segment{a: a, b: b}) }
	centerHigh := 0.25*(v0+v1+v2+v3) >= level

	switch code {
	case 1:
		add(p0, p3)
	case 2:
		add(p0, p1)
	case 3:
		add(p3, p1)
	case 4:
		add(p1, p2)
	case 5:
		if centerHigh {
			add(p0, p1)
			add(p2, p3)
		} else {
			add(p0, p3)
			add(p1, p2)
		}
	case 6:
		add(p0, p2)
	case 7:
		add(p2, p3)
	case 8:
		add(p2, p3)
	case 9:
		add(p0, p2)
	case 10:
		if centerHigh {
			add(p0, p3)
			add(p1, p2)
		} else {
			add(p0, p1)
			add(p2, p3)
		}
	case 11:
		add(p1, p2)
	case 12:
		add(p1, p3)
	case 13:
		add(p0, p1)
	case 14:
		add(p0, p3)
	}
	return dst
}

func pointOnEdge(at edgeFunc, x, y, edge int, level float64) Point {
	switch edge {
	case 0:
		return Point{X: float64(x) + crossing(at(x, y), at(x+1, y), level), Y: float64(y)}
	case 1:
		return Point{X: float64(x + 1), Y: float64(y) + crossing(at(x+1, y), at(x+1, y+1), level)}
	case 2:
		return Point{X: float64(x) + crossing(at(x, y+1), at(x+1, y+1), level), Y: float64(y + 1)}
	default:
		return Point{X: float64(x), Y: float64(y) + crossing(at(x, y), at(x, y+1), level)}
	}
}

func crossing(a, b, level float64) float64 {
	if b == a {
		return 0.5
	}
	return clamp((level-a)/(b-a), 0, 1)
}

type pointKey struct {
	x, y int64
}

func keyOf(p Point) pointKey {
	const scale = 1e7
	return pointKey{x: int64(math.Round(p.X * scale)), y: int64(math.Round(p.Y * scale))}
}

type link struct {
	segment int
	other   pointKey
}

func stitchSegments(segments []segment) [][]Point {
	if len(segments) == 0 {
		return nil
	}
	points := make(map[pointKey]Point)
	links := make(map[pointKey][]link)
	for i, s := range segments {
		a, b := keyOf(s.a), keyOf(s.b)
		if a == b {
			continue
		}
		points[a], points[b] = s.a, s.b
		links[a] = append(links[a], link{segment: i, other: b})
		links[b] = append(links[b], link{segment: i, other: a})
	}
	used := make([]bool, len(segments))
	paths := make([][]Point, 0, 16)

	walk := func(start pointKey, first link) []Point {
		path := []Point{points[start]}
		current := start
		next := first
		for {
			if used[next.segment] {
				break
			}
			used[next.segment] = true
			current = next.other
			path = append(path, points[current])
			if current == start {
				break
			}
			var found bool
			for _, candidate := range links[current] {
				if !used[candidate.segment] {
					next, found = candidate, true
					break
				}
			}
			if !found {
				break
			}
		}
		return path
	}

	// Open chains are started at endpoints first. The padded DEM normally
	// prevents them, but this keeps callers safe with malformed data.
	for key, list := range links {
		if len(list) == 1 {
			for _, candidate := range list {
				if !used[candidate.segment] {
					paths = append(paths, walk(key, candidate))
				}
			}
		}
	}
	for i, s := range segments {
		if used[i] {
			continue
		}
		a := keyOf(s.a)
		for _, candidate := range links[a] {
			if candidate.segment == i {
				paths = append(paths, walk(a, candidate))
				break
			}
		}
	}
	return paths
}

func samePoint(a, b Point) bool {
	return math.Abs(a.X-b.X) < 1e-8 && math.Abs(a.Y-b.Y) < 1e-8
}

func polylineLength(points []Point) float64 {
	var length float64
	for i := 1; i < len(points); i++ {
		length += math.Hypot(points[i].X-points[i-1].X, points[i].Y-points[i-1].Y)
	}
	return length
}
