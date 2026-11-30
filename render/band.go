package render

import (
	"ensglobe/ensemble"
	"ensglobe/geo"
)

// BandPoint is one densely sampled cross-section of the uncertainty envelope.
type BandPoint struct {
	Center geo.Vec3
	Normal geo.Vec3
	Radius float64
}

// BandRibbon is the continuous envelope boundary. Adjacent cells share the
// same left/right vertex, so the rasterized strip cannot develop seams or
// triangular spikes where the track curves.
type BandRibbon struct {
	Left  []geo.Vec3
	Right []geo.Vec3
}

// Ribbon builds the shared boundary vertices for the uncertainty envelope.
func Ribbon(points []BandPoint) BandRibbon {
	ribbon := BandRibbon{Left: make([]geo.Vec3, len(points)), Right: make([]geo.Vec3, len(points))}
	for i, bp := range points {
		radius := geo.Clamp(bp.Radius, geo.Rad(0.15), geo.Rad(5))
		ribbon.Left[i] = geo.Offset(bp.Center, bp.Normal, radius)
		ribbon.Right[i] = geo.Offset(bp.Center, bp.Normal, -radius)
	}
	ribbon.Left = smoothRibbonEdge(ribbon.Left)
	ribbon.Right = smoothRibbonEdge(ribbon.Right)
	return ribbon
}

// smoothRibbonEdge runs a short 1-2-1 filter over the dense boundary itself.
// The boundary is dense (six samples per forecast interval), so a small filter
// removes frame-boundary seams without blurring the envelope's overall shape.
func smoothRibbonEdge(edge []geo.Vec3) []geo.Vec3 {
	out := append([]geo.Vec3(nil), edge...)
	for pass := 0; pass < 4; pass++ {
		next := append([]geo.Vec3(nil), out...)
		for i := 1; i < len(out)-1; i++ {
			next[i] = out[i-1].Add(out[i].Scale(2)).Add(out[i+1]).Scale(0.25).Normalized()
		}
		out = next
	}
	return out
}

// BuildBand resamples the per-frame statistics onto a fine great-circle grid.
// The consensus track, tangent normal and radius are interpolated together,
// which removes the faceted edges produced by six-hourly frame spacing while
// preserving the robust 90th-percentile width.
func BuildBand(stats []ensemble.Stats, subdivisions int) []BandPoint {
	var valid []ensemble.Stats
	for _, st := range stats {
		if st.HasValue {
			valid = append(valid, st)
		}
	}
	if len(valid) < 2 || subdivisions < 1 {
		return nil
	}
	normals := smoothNormals(valid)
	radii := smoothRadii(valid)
	var out []BandPoint
	for i := 0; i+1 < len(valid); i++ {
		for k := 0; k < subdivisions; k++ {
			t := float64(k) / float64(subdivisions)
			out = append(out, interpolate(valid[i], valid[i+1], normals[i], normals[i+1], radii[i], radii[i+1], t))
		}
	}
	last := valid[len(valid)-1]
	out = append(out, BandPoint{Center: last.Mean, Normal: normals[len(normals)-1], Radius: radii[len(radii)-1]})
	out = smoothBandPoints(out)
	return out
}

// smoothBandPoints applies the same tangent-plane filter to the fully
// resampled sequence. At six subdivisions per interval, original frame
// boundaries are interior samples, so no seam can survive as a hard corner.
func smoothBandPoints(points []BandPoint) []BandPoint {
	out := append([]BandPoint(nil), points...)
	for pass := 0; pass < 3; pass++ {
		next := append([]BandPoint(nil), out...)
		for i := 1; i < len(out)-1; i++ {
			center := out[i].Center
			n0 := projectTangent(center, out[i-1].Normal)
			n1 := projectTangent(center, out[i].Normal)
			n2 := projectTangent(center, out[i+1].Normal)
			if n0.Dot(n1) < 0 {
				n0 = n0.Scale(-1)
			}
			if n2.Dot(n1) < 0 {
				n2 = n2.Scale(-1)
			}
			normal := n0.Add(n1.Scale(2)).Add(n2).Scale(0.25).Normalized()
			radius := (out[i-1].Radius + 2*out[i].Radius + out[i+1].Radius) / 4
			next[i] = BandPoint{Center: center, Normal: normal, Radius: radius}
		}
		out = next
	}
	return out
}

// InterpolateBand blends two adjacent frame statistics at parameter t.
func InterpolateBand(a, b ensemble.Stats, t float64) BandPoint {
	return interpolate(a, b, a.Normal, b.Normal, a.Radius, b.Radius, t)
}

func interpolate(a, b ensemble.Stats, na, nb geo.Vec3, ra, rb float64, t float64) BandPoint {
	center := geo.Slerp(a.Mean, b.Mean, t)
	normalA := projectTangent(center, na)
	normalB := projectTangent(center, nb)
	if normalA.Dot(normalB) < 0 {
		normalB = normalB.Scale(-1)
	}
	normal := normalA.Add(normalB).Normalized()
	radius := ra*(1-t) + rb*t
	return BandPoint{Center: center, Normal: normal, Radius: radius}
}

// smoothNormals applies several 1-2-1 passes in each local tangent plane.
// Sign alignment before averaging prevents the left/right flip that creates
// triangular spikes in the rendered envelope.
func smoothNormals(valid []ensemble.Stats) []geo.Vec3 {
	normals := make([]geo.Vec3, len(valid))
	for i, st := range valid {
		normals[i] = st.Normal.Normalized()
	}
	for pass := 0; pass < 5; pass++ {
		next := append([]geo.Vec3(nil), normals...)
		for i := range normals {
			center := valid[i].Mean
			acc := projectTangent(center, normals[i])
			weight := 1.0
			add := func(j, w float64) {
				if int(j) < 0 || int(j) >= len(normals) {
					return
				}
				n := projectTangent(center, normals[int(j)])
				if n.Dot(acc) < 0 {
					n = n.Scale(-1)
				}
				acc = acc.Add(n.Scale(w))
				weight += w
			}
			add(float64(i-1), 0.5)
			add(float64(i+1), 0.5)
			next[i] = acc.Scale(1 / weight).Normalized()
		}
		normals = next
	}
	return normals
}

// smoothRadii removes single-frame jumps in the percentile envelope while
// preserving the overall growth of the spread along the forecast.
func smoothRadii(valid []ensemble.Stats) []float64 {
	radii := make([]float64, len(valid))
	for i, st := range valid {
		radii[i] = st.Radius
	}
	for pass := 0; pass < 4; pass++ {
		next := append([]float64(nil), radii...)
		for i := range radii {
			sum, weight := radii[i], 1.0
			if i > 0 {
				sum += 0.5 * radii[i-1]
				weight += 0.5
			}
			if i+1 < len(radii) {
				sum += 0.5 * radii[i+1]
				weight += 0.5
			}
			next[i] = sum / weight
		}
		radii = next
	}
	return radii
}

func projectTangent(center, v geo.Vec3) geo.Vec3 {
	t := v.Sub(center.Scale(v.Dot(center)))
	if t.Norm() < 1e-12 {
		return v.Normalized()
	}
	return t.Normalized()
}
