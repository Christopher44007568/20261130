package render

import (
	"fmt"
	"io"
	"math"

	"roomcheck/internal/check"
	"roomcheck/internal/geom"
	"roomcheck/internal/layout"
)

// ASCII renders a rasterised top view to the writer. cellM is the world size
// of one character cell; higher resolution means a larger output.
func ASCII(w io.Writer, s *layout.Scene, rep *check.Report, cellM float64) {
	room := s.RoomPolygon()
	min, max := room.Bounds()
	cols := int(math.Ceil((max.X-min.X)/cellM)) + 1
	rows := int(math.Ceil((max.Y-min.Y)/cellM)) + 1
	grid := make([][]rune, rows)
	for r := range grid {
		grid[r] = make([]rune, cols)
		for c := range grid[r] {
			grid[r][c] = ' '
		}
	}

	stamp := func(p geom.Vec2, ch rune) {
		cx := int((p.X - min.X) / cellM)
		cy := int((max.Y - p.Y) / cellM)
		if cx >= 0 && cx < cols && cy >= 0 && cy < rows {
			if grid[cy][cx] == ' ' || ch == 'X' {
				grid[cy][cx] = ch
			}
		}
	}

	for _, e := range room.Edges() {
		length := geom.Dist(e[0], e[1])
		n := int(length/cellM) + 1
		for k := 0; k <= n; k++ {
			stamp(e[0].Add(e[1].Sub(e[0]).Scale(float64(k)/float64(n))), '#')
		}
	}
	for i := range s.Doors {
		d := &s.Doors[i]
		from, to := d.SweepAngles()
		step := 3.0
		if to < from {
			step = -3
		}
		for a := from; (step > 0 && a <= to) || (step < 0 && a >= to); a += step {
			leaf := d.LeafOBB(a)
			for _, corner := range leaf.Corners() {
				stamp(corner, '.')
			}
		}
		stamp(d.Hinge, 'D')
	}
	for i := range s.Furniture {
		f := &s.Furniture[i]
		ch := rune('F')
		if f.Fixed {
			ch = 'X'
		}
		for _, corner := range f.OBB().Corners() {
			stamp(corner, ch)
		}
		stamp(f.Center, ch)
	}
	for _, v := range rep.Violations {
		if v.Point != nil {
			stamp(*v.Point, '!')
		}
	}

	fmt.Fprintln(w, "Legend: # wall  F furniture  X fixed  D hinge  . sweep  ! conflict")
	for _, row := range grid {
		fmt.Fprintln(w, "|"+string(row)+"|")
	}
}
