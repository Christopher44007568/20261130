package main

const (
	stories   = 3
	floorH    = 3.0  // floor to floor height
	riserH    = 0.15 // exact riser height, never smoothed
	goingD    = 0.25 // tread depth
	risersPer = 10   // risers per flight (floorH/2/riserH)
	shaftW    = 4.0  // section width of the stair shaft
	wallL     = 0.0
	wallR     = shaftW
	flyRun    = float64(risersPer-1) * goingD // 2.25 m
	flightX0  = 0.25                          // flight A starts here
	flightX1  = flightX0 + flyRun             // 2.50 top of flight A
	landX1    = 3.75                          // landing ends / flight B starts
	railH     = 0.9
	slabTh    = 0.2
	winSill   = 0.55 // above half-landing
	winHead   = 0.85 // window height
	headRoom  = 1.2  // extra shaft height above the top landing
)

// Scene holds the section geometry of the stair shaft.
type Scene struct {
	Segs   []Segment
	Rails  [][]Vec2 // handrail polylines (overlay, not in radiosity)
	Fills  [][]Vec2 // stair body polygons (rendered solid)
	Width  float64
	Height float64
}

// addFlight appends one straight flight: nRiser risers of exactly riserH,
// starting at (x0, z0) (first riser foot), ascending in direction dir.
// Returns nosing points for the handrail.
func (sc *Scene) addFlight(x0, z0, dir float64) []Vec2 {
	up := Vec2{0, 1}
	var nosings []Vec2
	for i := 0; i < risersPer; i++ {
		x := x0 + dir*float64(i)*goingD
		zb := z0 + float64(i)*riserH
		zt := zb + riserH
		// riser faces back toward the approaching walker
		sc.Segs = append(sc.Segs, newSeg(
			Vec2{x, zb}, Vec2{x, zt}, Vec2{-dir, 0}, 0.5, 0, KindRiser))
		if i < risersPer-1 {
			sc.Segs = append(sc.Segs, newSeg(
				Vec2{x, zt}, Vec2{x + dir*goingD, zt}, up, 0.4, 0, KindTread))
		}
		nosings = append(nosings, Vec2{x, zt})
	}
	// sloped soffit under the flight
	p0 := Vec2{x0, z0 + riserH - slabTh}
	p1 := Vec2{x0 + dir*flyRun, z0 + floorH/2 - slabTh}
	sc.Segs = append(sc.Segs, newSeg(p0, p1, Vec2{0, -1}, 0.6, 0, KindSoffit))
	// solid body polygon between nosings and soffit
	body := append([]Vec2{}, nosings...)
	body = append(body, p1, p0)
	sc.Fills = append(sc.Fills, body)
	return nosings
}

// addRail builds a handrail polyline 0.9 m above the nosing line.
func (sc *Scene) addRail(nosings []Vec2, dir float64) {
	pts := make([]Vec2, 0, len(nosings)+2)
	first := nosings[0]
	last := nosings[len(nosings)-1]
	pts = append(pts, Vec2{first.X - dir*0.12, first.Y + railH})
	for _, p := range nosings {
		pts = append(pts, Vec2{p.X, p.Y + railH})
	}
	pts = append(pts, Vec2{last.X + dir*0.12, last.Y + railH})
	sc.Rails = append(sc.Rails, pts)
}

// buildSection assembles the 3-story stair shaft section.
func buildSection() *Scene {
	sc := &Scene{Width: shaftW, Height: floorH*stories + headRoom}
	up := Vec2{0, 1}
	down := Vec2{0, -1}
	left := Vec2{-1, 0}
	right := Vec2{1, 0}

	// outer walls; right wall carries a window at every half-landing
	sc.Segs = append(sc.Segs, newSeg(Vec2{wallL, 0}, Vec2{wallL, sc.Height}, right, 0.7, 0, KindWall))
	for k := 0; k < stories; k++ {
		z0 := floorH * float64(k)
		ws := z0 + floorH/2 + winSill
		we := ws + winHead
		top := z0 + floorH
		if k == stories-1 {
			top = sc.Height
		}
		sc.Segs = append(sc.Segs, newSeg(Vec2{wallR, z0}, Vec2{wallR, ws}, left, 0.7, 0, KindWall))
		sc.Segs = append(sc.Segs, newSeg(Vec2{wallR, we}, Vec2{wallR, top}, left, 0.7, 0, KindWall))
		sc.Segs = append(sc.Segs, newSeg(Vec2{wallR, ws}, Vec2{wallR, we}, left, 0, 1.0, KindWindow))
	}

	// ground floor (full width) and roof
	sc.Segs = append(sc.Segs, newSeg(Vec2{wallL, 0}, Vec2{wallR, 0}, up, 0.35, 0, KindFloor))
	sc.Segs = append(sc.Segs, newSeg(Vec2{wallL, sc.Height}, Vec2{wallR, sc.Height}, down, 0.7, 0, KindCeil))

	for k := 0; k < stories; k++ {
		z0 := floorH * float64(k)
		// flight A: rises left -> right
		nosA := sc.addFlight(flightX0, z0, +1)
		sc.addRail(nosA, +1)
		// half landing slab
		zl := z0 + floorH/2
		sc.Segs = append(sc.Segs, newSeg(Vec2{flightX1, zl}, Vec2{landX1, zl}, up, 0.35, 0, KindFloor))
		sc.Segs = append(sc.Segs, newSeg(Vec2{flightX1, zl - slabTh}, Vec2{landX1, zl - slabTh}, down, 0.6, 0, KindSoffit))
		sc.Rails = append(sc.Rails, []Vec2{{flightX1, zl + railH}, {landX1, zl + railH}})
		// flight B: rises right -> left back up to next floor
		nosB := sc.addFlight(landX1, zl, -1)
		sc.addRail(nosB, -1)
		// next floor slab: only over x in [wallL, flightB top], rest is the void
		zf := z0 + floorH
		topX := landX1 - flyRun // 1.5
		sc.Segs = append(sc.Segs, newSeg(Vec2{wallL, zf}, Vec2{topX, zf}, up, 0.35, 0, KindFloor))
		sc.Segs = append(sc.Segs, newSeg(Vec2{wallL, zf - slabTh}, Vec2{topX, zf - slabTh}, down, 0.6, 0, KindCeil))
	}
	return sc
}

// buildPlan returns the horizontal slice scene at walking height:
// room outline with the window wall, for the floor-overview render.
func buildPlan() (segs []Segment, w, h float64) {
	w, h = shaftW, 2.6
	win0, win1 := 0.7, 1.9
	up := Vec2{0, 1}
	down := Vec2{0, -1}
	left := Vec2{-1, 0}
	right := Vec2{1, 0}
	segs = append(segs, newSeg(Vec2{0, 0}, Vec2{w, 0}, up, 0.7, 0, KindWall))
	segs = append(segs, newSeg(Vec2{0, h}, Vec2{w, h}, down, 0.7, 0, KindWall))
	segs = append(segs, newSeg(Vec2{0, 0}, Vec2{0, h}, right, 0.7, 0, KindWall))
	segs = append(segs, newSeg(Vec2{w, 0}, Vec2{w, win0}, left, 0.7, 0, KindWall))
	segs = append(segs, newSeg(Vec2{w, win1}, Vec2{w, h}, left, 0.7, 0, KindWall))
	segs = append(segs, newSeg(Vec2{w, win0}, Vec2{w, win1}, left, 0, 1.0, KindWindow))
	return segs, w, h
}
