package render

import (
	"fmt"
	"sort"
	"strings"

	"roadtrace/internal/route"
)

type camera struct {
	pos     route.Vec3
	forward route.Vec3
	right   route.Vec3
	up      route.Vec3
	focal   float64
	cx      float64
	cy      float64
	near    float64
}

type projected struct {
	x, y  float64
	depth float64
}

type polygon struct {
	points  []route.Vec3
	fill    string
	stroke  string
	width   float64
	opacity float64
	bias    float64
}

func chaseCamera(v route.Vehicle) camera {
	forward := route.V(v.Forward.X, 0, v.Forward.Z).Normalized()
	right := route.V(v.Right.X, 0, v.Right.Z).Normalized()
	center := v.Point(0, 0.72, 0.2)
	pos := center.Sub(forward.Mul(10.8)).Add(right.Mul(7.6)).Add(route.V(0, 5.2, 0))
	target := center.Add(forward.Mul(4.2)).Add(route.V(0, 0.55, 0))
	view := target.Sub(pos).Normalized()
	camRight := view.Cross(route.V(0, 1, 0)).Normalized()
	camUp := camRight.Cross(view).Normalized()
	return camera{
		pos:     pos,
		forward: view,
		right:   camRight,
		up:      camUp,
		focal:   730,
		cx:      400,
		cy:      218,
		near:    0.55,
	}
}

func (c camera) project(p route.Vec3) (projected, bool) {
	rel := p.Sub(c.pos)
	depth := rel.Dot(c.forward)
	if depth < c.near {
		return projected{}, false
	}
	x := rel.Dot(c.right)
	y := rel.Dot(c.up)
	return projected{
		x:     c.cx + x/depth*c.focal,
		y:     c.cy - y/depth*c.focal,
		depth: depth,
	}, true
}

func (c camera) projectClipped(points []route.Vec3) ([]projected, float64, bool) {
	clipped := clipNear(points, c.pos, c.forward, c.near)
	if len(clipped) < 3 {
		return nil, 0, false
	}
	out := make([]projected, 0, len(clipped))
	depthSum := 0.0
	for _, p := range clipped {
		pp, ok := c.project(p)
		if !ok {
			continue
		}
		out = append(out, pp)
		depthSum += pp.depth
	}
	if len(out) < 3 {
		return nil, 0, false
	}
	return out, depthSum / float64(len(out)), true
}

func clipNear(points []route.Vec3, origin, forward route.Vec3, near float64) []route.Vec3 {
	if len(points) < 3 {
		return nil
	}
	depth := func(p route.Vec3) float64 { return p.Sub(origin).Dot(forward) }
	result := make([]route.Vec3, 0, len(points)+2)
	previous := points[len(points)-1]
	previousDepth := depth(previous)
	previousInside := previousDepth >= near

	for _, current := range points {
		currentDepth := depth(current)
		currentInside := currentDepth >= near
		if currentInside != previousInside {
			f := (near - previousDepth) / (currentDepth - previousDepth)
			result = append(result, previous.Lerp(current, f))
		}
		if currentInside {
			result = append(result, current)
		}
		previous, previousDepth, previousInside = current, currentDepth, currentInside
	}
	return result
}

func (c camera) drawPolygons(polys []polygon) string {
	type visiblePoly struct {
		p     polygon
		pts   []projected
		depth float64
	}
	visible := make([]visiblePoly, 0, len(polys))
	for _, p := range polys {
		pts, depth, ok := c.projectClipped(p.points)
		if !ok {
			continue
		}
		visible = append(visible, visiblePoly{p: p, pts: pts, depth: depth + p.bias})
	}
	sort.SliceStable(visible, func(i, j int) bool {
		return visible[i].depth > visible[j].depth
	})

	var b strings.Builder
	for _, item := range visible {
		b.WriteString(`<polygon points="`)
		for i, pt := range item.pts {
			if i > 0 {
				b.WriteByte(' ')
			}
			fmt.Fprintf(&b, "%.2f,%.2f", pt.x, pt.y)
		}
		b.WriteString(`" fill="`)
		b.WriteString(item.p.fill)
		b.WriteByte('"')
		if item.p.stroke != "" {
			b.WriteString(` stroke="`)
			b.WriteString(item.p.stroke)
			b.WriteByte('"')
			if item.p.width > 0 {
				fmt.Fprintf(&b, ` stroke-width="%.2f"`, item.p.width)
			}
		}
		if item.p.opacity > 0 && item.p.opacity < 1 {
			fmt.Fprintf(&b, ` opacity="%.3f"`, item.p.opacity)
		}
		b.WriteString(`/>`)
	}
	return b.String()
}

func addQuad(dst []polygon, a, b, c, d route.Vec3, fill string) []polygon {
	return append(dst, polygon{points: []route.Vec3{a, b, c, d}, fill: fill, opacity: 1})
}

func addPoly(dst []polygon, pts []route.Vec3, fill string, opacity float64) []polygon {
	return append(dst, polygon{points: pts, fill: fill, opacity: opacity})
}
