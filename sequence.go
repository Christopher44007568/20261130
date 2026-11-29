package main

// WindSample is one arrow after density reduction, field evaluation,
// temporal angle stabilisation and land fitting.
type WindSample struct {
	Key    uint64
	Screen Vec2
	Map    Vec2
	Speed  float64
	Angle  float64
	Arrow  Arrow
}

// Layer holds the immutable geometry and sample sites for one camera/LOD.
// Only the wind values change from frame to frame.
type Layer struct {
	Index int
	View  View
	Land  Land
	Seeds []seed
}

func newLayer(index int, view View, mapLand Land) Layer {
	projected := Land{}
	for _, p := range mapLand.Polygons {
		projected.Polygons = append(projected.Polygons, Polygon{
			Points: view.projectPolygon(p),
		})
	}
	return Layer{
		Index: index, View: view, Land: projected,
		Seeds: thinSeeds(view, 6),
	}
}

func newLayers(mapLand Land, views []View) []Layer {
	layers := make([]Layer, len(views))
	for i, v := range views {
		layers[i] = newLayer(i, v, mapLand)
	}
	return layers
}

func (l Layer) sampleKey(s seed) uint64 {
	return uint64(l.Index+1)<<56 | s.key
}

// BuildSamples evaluates one frame. prev carries unwrapped headings from the
// preceding frame; it is keyed by the stable sample site, not by slice order.
func (l Layer) BuildSamples(frame int, prev map[uint64]float64) []WindSample {
	out := make([]WindSample, 0, len(l.Seeds))
	for _, site := range l.Seeds {
		mapPos := l.View.unproject(site.screen)
		speed, rawAngle := windAt(mapPos, frame)
		key := l.sampleKey(site)
		angle := rawAngle
		if old, ok := prev[key]; ok {
			angle = stableAngle(old, rawAngle)
		}
		prev[key] = angle

		if speed <= calmSpeed {
			const radius = 2.15
			if !calmMarkerClear(site.screen, radius, l.Land) {
				continue
			}
			out = append(out, WindSample{
				Key: key, Screen: site.screen, Map: mapPos,
				Speed: speed, Angle: angle,
				Arrow: Arrow{
					Center: site.screen, Angle: angle, Calm: true,
					CalmRadius: radius, Width: arrowWidth,
				},
			})
			continue
		}

		length := windLength(speed)
		arrow, ok := fitArrow(site.screen, angle, length, arrowWidth, l.Land)
		if !ok {
			continue
		}
		out = append(out, WindSample{
			Key: key, Screen: site.screen, Map: mapPos,
			Speed: speed, Angle: angle, Arrow: arrow,
		})
	}
	return out
}
