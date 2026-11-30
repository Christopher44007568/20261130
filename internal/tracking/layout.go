package tracking

import "tracker/internal/geom"

// WorldMarker is a fixed point on the tracked background plane.
type WorldMarker struct {
	ID    int
	Label string
	World geom.Vec2
}

// DefaultLayout is the eight-target wall used by the demo and the supplied
// plate sequence. Its units are arbitrary metric units on the z=0 plane.
func DefaultLayout() []WorldMarker {
	return []WorldMarker{
		{ID: 0, Label: "A", World: geom.Vec2{X: -1.05, Y: -0.58}},
		{ID: 1, Label: "B", World: geom.Vec2{X: 0.00, Y: -0.76}},
		{ID: 2, Label: "C", World: geom.Vec2{X: 1.05, Y: -0.52}},
		{ID: 3, Label: "D", World: geom.Vec2{X: -1.25, Y: 0.45}},
		{ID: 4, Label: "E", World: geom.Vec2{X: -0.63, Y: 0.62}},
		{ID: 5, Label: "F", World: geom.Vec2{X: 0.00, Y: 0.47}},
		{ID: 6, Label: "G", World: geom.Vec2{X: 0.63, Y: 0.68}},
		{ID: 7, Label: "H", World: geom.Vec2{X: 1.25, Y: 0.42}},
	}
}

// Rows groups the layout by world Y, preserving the layout order.
func Rows(layout []WorldMarker) [][]int {
	if len(layout) == 0 {
		return nil
	}
	ys := make([]float64, 0, len(layout))
	for _, m := range layout {
		ys = append(ys, m.World.Y)
	}
	groups := [][]int{}
	for i, m := range layout {
		placed := false
		for g := range groups {
			d := m.World.Y - layout[groups[g][0]].World.Y
			if d > -0.20 && d < 0.20 {
				groups[g] = append(groups[g], i)
				placed = true
				break
			}
		}
		if !placed {
			groups = append(groups, []int{i})
		}
	}
	// With the virtual camera's downward image Y, smaller world Y appears
	// higher in the plate.
	for i := 0; i < len(groups); i++ {
		for j := i + 1; j < len(groups); j++ {
			yi := layout[groups[i][0]].World.Y
			yj := layout[groups[j][0]].World.Y
			if yj < yi {
				groups[i], groups[j] = groups[j], groups[i]
			}
		}
	}
	for _, g := range groups {
		for i := 0; i < len(g); i++ {
			for j := i + 1; j < len(g); j++ {
				if layout[g[j]].World.X < layout[g[i]].World.X {
					g[i], g[j] = g[j], g[i]
				}
			}
		}
	}
	return groups
}
