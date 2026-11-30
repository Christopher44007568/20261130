package render

import (
	"math"

	"roadtrace/internal/route"
)

func (r *Renderer) scenery(car route.Vehicle) []polygon {
	base := car.State.Pose.Distance
	polys := make([]polygon, 0, 100)
	for i := 0; i < 11; i++ {
		d := base - 26 + float64(i)*7.4
		li := -12.5 - 1.8*math.Sin(float64(i)*2.13)
		ri := 11.0 + 2.5*math.Sin(float64(i)*1.37+1.4)
		polys = addTree(polys, r.Track.SurfacePoint(d, li), 3.4+1.5*math.Abs(math.Sin(float64(i))), i%2)
		polys = addTree(polys, r.Track.SurfacePoint(d+3.8, ri), 2.8+1.1*math.Abs(math.Cos(float64(i))), (i+1)%2)
	}
	for i := 0; i < 8; i++ {
		d := base - 22 + float64(i)*8.2
		lat := -6.2 - 1.2*math.Cos(float64(i)*1.8)
		ground := r.Track.SurfacePoint(d, lat)
		size := .55 + .25*math.Abs(math.Sin(float64(i)*3.1))
		polys = addRock(polys, ground, size, i%3)
	}
	return polys
}

func addTree(dst []polygon, ground route.Vec3, height float64, variant int) []polygon {
	trunkStyle := boxStyle{
		top: "#514232", bottom: "#241c17", left: "#3c3025",
		right: "#5b4632", front: "#4c3928", back: "#2e251d",
	}
	trunkHeight := height * .33
	dst = addBox(dst, ground.Add(route.V(0, trunkHeight/2, 0)),
		route.V(1, 0, 0), route.V(0, 1, 0), route.V(0, 0, 1),
		0.16+height*.015, trunkHeight, 0.16+height*.015, trunkStyle)

	greens := [][]string{
		{"#263f35", "#2f4b3c", "#1f352e", "#38513f"},
		{"#2b4437", "#385442", "#22382f", "#436048"},
		{"#243a32", "#304b3b", "#1a2d28", "#3d5641"},
	}
	palette := greens[variant%len(greens)]
	layers := []struct{ y, radius, h float64 }{
		{trunkHeight + height*.20, height * .22, height * .42},
		{trunkHeight + height*.42, height * .16, height * .36},
		{trunkHeight + height*.62, height * .10, height * .28},
	}
	for li, layer := range layers {
		center := ground.Add(route.V(0, layer.y, 0))
		tip := center.Add(route.V(0, layer.h, 0))
		ring := make([]route.Vec3, 5)
		for i := range ring {
			a := 2*math.Pi*float64(i)/5 + float64(li)*.4
			ring[i] = center.Add(route.V(math.Cos(a)*layer.radius, 0, math.Sin(a)*layer.radius))
		}
		for i := range ring {
			j := (i + 1) % len(ring)
			dst = append(dst, polygon{
				points: []route.Vec3{ring[i], ring[j], tip},
				fill:   palette[(i+li)%len(palette)],
			})
		}
	}
	return dst
}

func addRock(dst []polygon, ground route.Vec3, size float64, variant int) []polygon {
	fills := [][]string{
		{"#6c6758", "#575348", "#7b7461"},
		{"#625f53", "#4d4b43", "#716a59"},
		{"#756e5c", "#5b574c", "#827966"},
	}
	ps := fills[variant%len(fills)]
	points := []route.Vec3{
		ground.Add(route.V(-size, 0, -size*.7)),
		ground.Add(route.V(size, 0, -size*.4)),
		ground.Add(route.V(size*.7, size*.8, size*.3)),
		ground.Add(route.V(-size*.6, size*.55, size*.7)),
	}
	dst = append(dst,
		polygon{points: []route.Vec3{points[0], points[1], points[2], points[3]}, fill: ps[2]},
		polygon{points: []route.Vec3{points[0], points[1], points[2]}, fill: ps[1]},
		polygon{points: []route.Vec3{points[0], points[2], points[3]}, fill: ps[0]},
	)
	return dst
}
