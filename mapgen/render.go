package main

// ss is the supersampling factor used for anti-aliasing.
const ss = 2

// scene bundles everything one zoom level renders.
type scene struct {
	style    Style
	cam      camera // in final output pixels
	regions  []Region
	borders  []Region
	outer    Polygon
	water    []Polygon
	river    Polyline
	roads    []Polyline
	streets  []Polyline
	stLabels []streetLabel
}

type streetLabel struct {
	name string
	mid  Point
}

// deviceCam scales the scene camera into supersampled device pixels.
func (sc scene) deviceCam() camera {
	return camera{
		scale: sc.cam.scale * ss,
		cx:    sc.cam.cx, cy: sc.cam.cy,
		w: sc.cam.w * ss, h: sc.cam.h * ss,
	}
}

// renderScene draws all layers in back-to-front order and returns the
// supersampled canvas. Layer order is the core of the blending design:
//
//	background → region fills → water → roads/streets → boundary glow+core → labels
//
// Fills sit under the basemap so water and roads stay crisp; boundaries sit
// above everything with a glow so the basemap can never swallow them.
func renderScene(sc scene) *canvas {
	st := sc.style
	cam := sc.deviceCam()
	c := newCanvas(st.Width*ss, st.Height*ss, st.Bg)

	// Layer 1: region fills, pixel-assigned so neighbours never bleed.
	c.fillRegions(sc.regions, paletteAll(), cam, st.FillA)

	// Layer 2: water.
	for _, lake := range sc.water {
		c.fillPolygon(lake, cam, st.Water)
	}
	if len(sc.river) > 1 {
		c.strokeLine(sc.river, cam, st.WaterW*ss, st.Water)
	}

	// Layer 3: roads and streets (casing + inner).
	if st.ShowRoads {
		for _, line := range sc.roads {
			c.strokeLine(line, cam, (st.RoadW+2.5)*ss, st.RoadCase)
		}
		for _, line := range sc.roads {
			c.strokeLine(line, cam, st.RoadW*ss, st.RoadIn)
		}
	}
	if st.ShowStreets {
		for _, line := range sc.streets {
			c.strokeLine(line, cam, (st.StreetW+2)*ss, st.RoadCase)
		}
		for _, line := range sc.streets {
			c.strokeLine(line, cam, st.StreetW*ss, st.RoadIn)
		}
	}

	// Layer 4: boundary glow, then crisp cores — always above the basemap.
	for _, b := range sc.borders {
		ring := closed(b.Poly)
		c.glowLine(ring, cam, (st.BorderW/2+st.GlowR)*ss, st.BorderGlow)
		c.strokeLine(ring, cam, st.BorderW*ss, st.BorderCore)
	}
	if len(sc.outer) > 0 {
		ring := closed(sc.outer)
		c.glowLine(ring, cam, (st.OuterW/2+st.GlowR*1.4)*ss, st.BorderGlow)
		c.strokeLine(ring, cam, st.OuterW*ss, st.BorderCore)
	}

	// Layer 5: labels with screen-space collision avoidance.
	lp := &labelPlacer{}
	for _, r := range sc.regions {
		lp.placeRegionLabel(c, r, cam, st)
	}
	for _, sl := range sc.stLabels {
		lp.placeStreetLabel(c, sl, cam, st)
	}

	// Header.
	c.drawTextHalo(36*ss, 30*ss, st.Title, 4*ss, st.LabelCol, st.LabelHalo)
	c.drawText(36*ss, 66*ss, st.Sub, 2*ss, hex(0xC36C4D, 1))
	return c
}
