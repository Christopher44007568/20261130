package render

import "roadtrace/internal/route"

type boxStyle struct {
	top    string
	bottom string
	left   string
	right  string
	front  string
	back   string
}

func addBox(
	dst []polygon,
	center, right, up, forward route.Vec3,
	width, height, length float64,
	style boxStyle,
) []polygon {
	hw, hh, hl := width/2, height/2, length/2
	p := func(x, y, z float64) route.Vec3 {
		return center.Add(right.Mul(x)).Add(up.Mul(y)).Add(forward.Mul(z))
	}
	lb := p(-hw, -hh, -hl)
	rb := p(hw, -hh, -hl)
	rf := p(hw, -hh, hl)
	lf := p(-hw, -hh, hl)
	lt := p(-hw, hh, -hl)
	rt := p(hw, hh, -hl)
	rtf := p(hw, hh, hl)
	ltf := p(-hw, hh, hl)

	dst = append(dst,
		polygon{points: []route.Vec3{lt, rt, rtf, ltf}, fill: style.top},
		polygon{points: []route.Vec3{lb, rb, rf, lf}, fill: style.bottom},
		polygon{points: []route.Vec3{lb, lf, ltf, lt}, fill: style.left},
		polygon{points: []route.Vec3{rb, rf, rtf, rt}, fill: style.right},
		polygon{points: []route.Vec3{lf, rf, rtf, ltf}, fill: style.front},
		polygon{points: []route.Vec3{lb, rb, rt, lt}, fill: style.back},
	)
	return dst
}

func addBeam(dst []polygon, a, b route.Vec3, width float64, right route.Vec3, fill string) []polygon {
	side := right.Mul(width / 2)
	return append(dst, polygon{
		points: []route.Vec3{a.Sub(side), b.Sub(side), b.Add(side), a.Add(side)},
		fill:   fill,
	})
}
