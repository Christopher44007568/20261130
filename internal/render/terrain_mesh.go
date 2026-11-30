package render

import (
	"math"

	"roadtrace/internal/route"
)

func (r *Renderer) terrain(car route.Vehicle) []polygon {
	base := car.State.Pose.Distance
	const step = 1.45
	before, after := 32.0, 48.0
	count := int((before + after) / step)
	polys := make([]polygon, 0, count*22)

	roadFills := []string{"#22292d", "#252c30", "#293034"}
	cutOffsets := []float64{-3.25, -4.10, -5.30, -6.90, -9.10, -12.20, -16.00, -20.50}
	cutFills := []string{"#5d594d", "#625c4b", "#575847", "#4d5747", "#445346", "#3b4b41", "#35443c"}
	valleyOffsets := []float64{3.25, 4.10, 5.40, 7.30, 10.20, 14.00, 19.00}
	valleyFills := []string{"#4c5546", "#465243", "#3d4d40", "#34473e", "#2e403a", "#293a36"}

	for i := 0; i < count; i++ {
		d0 := base - before + float64(i)*step
		d1 := d0 + step
		roadTone := roadFills[(i/3+1)%len(roadFills)]
		polys = addQuad(polys,
			r.Track.RoadPoint(d0, -3.25), r.Track.RoadPoint(d1, -3.25),
			r.Track.RoadPoint(d1, -2.94), r.Track.RoadPoint(d0, -2.94), "#2d3437")
		polys = addQuad(polys,
			r.Track.RoadPoint(d0, -2.94), r.Track.RoadPoint(d1, -2.94),
			r.Track.RoadPoint(d1, 2.94), r.Track.RoadPoint(d0, 2.94), roadTone)
		polys = addQuad(polys,
			r.Track.RoadPoint(d0, 2.94), r.Track.RoadPoint(d1, 2.94),
			r.Track.RoadPoint(d1, 3.25), r.Track.RoadPoint(d0, 3.25), "#343b3d")

		polys = addQuad(polys,
			r.Track.RoadPoint(d0, -4.10), r.Track.RoadPoint(d1, -4.10),
			r.Track.RoadPoint(d1, -3.25), r.Track.RoadPoint(d0, -3.25), "#56554a")
		polys = addQuad(polys,
			r.Track.RoadPoint(d0, 3.25), r.Track.RoadPoint(d1, 3.25),
			r.Track.RoadPoint(d1, 4.10), r.Track.RoadPoint(d0, 4.10), "#4b5345")

		for band := 0; band < len(cutOffsets)-1; band++ {
			a, b := cutOffsets[band], cutOffsets[band+1]
			fill := cutFills[(band+i/5)%len(cutFills)]
			polys = addQuad(polys,
				r.Track.SurfacePoint(d0, a), r.Track.SurfacePoint(d1, a),
				r.Track.SurfacePoint(d1, b), r.Track.SurfacePoint(d0, b), fill)
			if i%7 == 0 {
				accent := r.Track.SurfacePoint(d0, a)
				bc := r.Track.SurfacePoint(d0, b)
				accent2 := r.Track.SurfacePoint(d0+0.18, b)
				accent1 := r.Track.SurfacePoint(d0+0.18, a)
				polys = addPoly(polys, []route.Vec3{accent, accent1, accent2, bc}, "#8a8066", .22)
			}
		}
		for band := 0; band < len(valleyOffsets)-1; band++ {
			a, b := valleyOffsets[band], valleyOffsets[band+1]
			fill := valleyFills[(band+i/6)%len(valleyFills)]
			polys = addQuad(polys,
				r.Track.SurfacePoint(d0, a), r.Track.SurfacePoint(d1, a),
				r.Track.SurfacePoint(d1, b), r.Track.SurfacePoint(d0, b), fill)
		}

		polys = roadRibbon(polys, r.Track, d0, d1, -3.04, 0.11, "#d6ceb0", .74)
		polys = roadRibbon(polys, r.Track, d0, d1, 3.04, 0.11, "#d6ceb0", .74)
		if int(math.Floor(d0/3.4))%2 == 0 {
			polys = roadRibbon(polys, r.Track, d0, d1, 0, 0.105, "#dfcb7b", .88)
		}
	}
	return polys
}

func roadRibbon(
	dst []polygon,
	track *route.Track,
	d0, d1, lateral, width float64,
	fill string,
	opacity float64,
) []polygon {
	return append(dst, polygon{
		points: []route.Vec3{
			track.RoadPoint(d0, lateral-width/2),
			track.RoadPoint(d1, lateral-width/2),
			track.RoadPoint(d1, lateral+width/2),
			track.RoadPoint(d0, lateral+width/2),
		},
		fill:    fill,
		opacity: opacity,
	})
}

func (r *Renderer) roadFurniture(car route.Vehicle) []polygon {
	base := car.State.Pose.Distance
	const step = 2.9
	before, after := 29.0, 41.0
	count := int((before + after) / step)
	polys := make([]polygon, 0, count*9)
	steel := boxStyle{
		top: "#d9d8ca", bottom: "#555b5b", left: "#9a9f99",
		right: "#777f7c", front: "#b7bab0", back: "#686e6c",
	}

	for i := 0; i <= count; i++ {
		d := base - before + float64(i)*step
		p0 := r.Track.SurfacePoint(d, 3.70)
		p1 := r.Track.SurfacePoint(d+step, 3.70)
		rail0 := p0.Add(route.V(0, 0.79, 0))
		rail1 := p1.Add(route.V(0, 0.79, 0))
		polys = addBeam(polys, rail0, rail1, 0.09, route.V(0, 1, 0), "#c9c8b8")
		polys = addBeam(polys, rail0.Sub(route.V(0, 0.14, 0)), rail1.Sub(route.V(0, 0.14, 0)), 0.05, route.V(0, 1, 0), "#747d78")

		if i%2 == 0 {
			pose := r.Track.AtDistance(d)
			center := p0.Add(route.V(0, 0.40, 0))
			polys = addBox(polys, center,
				route.V(pose.Right.X, 0, pose.Right.Z).Normalized(), route.V(0, 1, 0),
				route.V(pose.Forward.X, 0, pose.Forward.Z).Normalized(),
				0.10, 0.82, 0.10, steel)
		}
	}
	return polys
}
