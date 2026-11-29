package main

import (
	"math"
	"sort"
)

const (
	calmSpeed    = 0.7
	arrowWidth   = 2.1
	arrowPadding = 1.1
)

type seed struct {
	key      uint64
	row, col int
	screen   Vec2
	priority uint32
}

type Arrow struct {
	Center     Vec2
	Angle      float64
	Length     float64
	Width      float64
	HeadLength float64
	HeadHalf   float64
	Calm       bool
	CalmRadius float64
}

func makeArrow(center Vec2, angle, length, width float64) Arrow {
	headLen := clamp(length*0.26, 2.0, 3.8)
	return Arrow{
		Center: center, Angle: angle, Length: length, Width: width,
		HeadLength: headLen, HeadHalf: clamp(width*0.82, 1.4, 2.1),
	}
}

func (a Arrow) unit() Vec2 {
	return Vec2{X: math.Cos(a.Angle), Y: math.Sin(a.Angle)}
}

func (a Arrow) tail() Vec2 {
	return a.Center.Sub(a.unit().Mul(a.Length * 0.5))
}

func (a Arrow) head() Vec2 {
	return a.Center.Add(a.unit().Mul(a.Length * 0.5))
}

func (a Arrow) headCorners() (Vec2, Vec2) {
	u := a.unit()
	n := Vec2{X: -u.Y, Y: u.X}
	base := a.head().Sub(u.Mul(a.HeadLength))
	return base.Add(n.Mul(a.HeadHalf)), base.Sub(n.Mul(a.HeadHalf))
}

func arrowClear(a Arrow, land Land) bool {
	if land.SignedClearance(a.Center) < a.Width*0.5+arrowPadding {
		return false
	}
	n := max(5, int(math.Ceil(a.Length/1.5))+1)
	for _, p := range SegmentPoints(a.tail(), a.head(), n) {
		if land.SignedClearance(p) < a.Width*0.5+arrowPadding {
			return false
		}
	}
	left, right := a.headCorners()
	for _, p := range []Vec2{left, right} {
		if land.SignedClearance(p) < arrowPadding {
			return false
		}
	}
	tip := a.head()
	for _, edge := range [][2]Vec2{{tip, left}, {tip, right}, {left, right}} {
		for _, p := range SegmentPoints(edge[0], edge[1], 4) {
			if land.SignedClearance(p) < arrowPadding {
				return false
			}
		}
	}
	return true
}

func fitArrow(center Vec2, angle, length, width float64, land Land) (Arrow, bool) {
	for n := 12; n >= 4; n-- {
		trial := length * float64(n) / 12
		if trial < 2.5 {
			continue
		}
		a := makeArrow(center, angle, trial, width)
		if arrowClear(a, land) {
			return a, true
		}
	}
	return Arrow{}, false
}

func calmMarkerClear(center Vec2, radius float64, land Land) bool {
	if land.SignedClearance(center) < radius+arrowPadding {
		return false
	}
	for i := 0; i < 8; i++ {
		th := float64(i) * math.Pi / 4
		p := center.Add(Vec2{X: math.Cos(th), Y: math.Sin(th)}.Mul(radius))
		if land.SignedClearance(p) < arrowPadding {
			return false
		}
	}
	return true
}

// unwrapNear chooses the equivalent angle nearest to ref. Angles from
// atan2 naturally jump between -pi and +pi; arrows must not flip because of
// that representation detail.
func unwrapNear(raw, ref float64) float64 {
	delta := math.Mod(raw-ref+math.Pi, 2*math.Pi)
	if delta < 0 {
		delta += 2 * math.Pi
	}
	delta -= math.Pi
	return ref + delta
}

func shortestAngle(a, b float64) float64 {
	d := math.Abs(unwrapNear(a, b) - b)
	return d
}

// stableAngle keeps the same sample's heading on the same branch from one
// frame to the next, and limits pathological jumps without quantising wind.
func stableAngle(prev, raw float64) float64 {
	a := unwrapNear(raw, prev)
	d := a - prev
	const maxStep = 0.45
	if d > maxStep {
		a = prev + maxStep
	} else if d < -maxStep {
		a = prev - maxStep
	}
	return a
}

// windAt is a smooth synthetic field. It deliberately avoids random noise:
// time only rotates and strengthens broad patterns, so neighbouring arrows
// stay coherent from frame to frame.
func windAt(p Vec2, frame int) (speed, angle float64) {
	t := float64(frame) / float64(TotalFrames-1)
	phase := 2 * math.Pi * t

	baseAngle := -0.20 + 0.032*float64(frame)
	shear := 0.20*math.Sin(p.Y/75-0.30*phase) +
		0.12*math.Cos(p.X/95+0.20*phase)
	wake := 0.14 * math.Sin(2*math.Atan2(p.Y-mapPivot.Y, p.X-mapPivot.X)-0.2*phase)
	angle = baseAngle + shear + wake

	baseSpeed := 2.5 + 3.2*t
	baseSpeed += 0.8 * math.Sin(0.45*phase+p.X/105)
	strongRamp := smoothstep(0.15, 0.72, t)
	galeZone := gauss(p, Vec2{X: 155, Y: 146}, 29, 15)
	gustBand := gauss(p, Vec2{X: 178, Y: 128}, 32, 62)
	speed = baseSpeed + strongRamp*(10.8*galeZone+1.6*gustBand)

	// A persistent sheltered pocket west of the island supplies calm markers
	// even at the beginning of the sequence.
	lee := gauss(p, Vec2{X: 105, Y: 127}, 25, 22)
	speed -= (1.0 + 2.6*(1-t)) * lee
	if speed < 0 {
		speed = 0
	}
	return speed, angle
}

func gauss(p, c Vec2, sx, sy float64) float64 {
	dx := (p.X - c.X) / sx
	dy := (p.Y - c.Y) / sy
	return math.Exp(-0.5 * (dx*dx + dy*dy))
}

func windLength(speed float64) float64 {
	if speed <= calmSpeed {
		return 0
	}
	return lerp(3.8, 16, smoothstep(calmSpeed, 13.5, speed))
}

func speedColor(speed float64) RGB8 {
	type stop struct {
		v float64
		c RGB8
	}
	stops := [...]stop{
		{0.0, RGB8{140, 205, 218}},
		{2.5, RGB8{82, 194, 209}},
		{4.5, RGB8{37, 170, 186}},
		{8.5, RGB8{45, 172, 152}},
		{11.0, RGB8{231, 175, 54}},
		{18.0, RGB8{231, 175, 54}},
	}
	if speed <= stops[0].v {
		return stops[0].c
	}
	for i := 1; i < len(stops); i++ {
		if speed <= stops[i].v {
			t := (speed - stops[i-1].v) / (stops[i].v - stops[i-1].v)
			return mixRGB(stops[i-1].c, stops[i].c, t)
		}
	}
	return stops[len(stops)-1].c
}

type RGB8 struct {
	R, G, B uint8
}

func mixRGB(a, b RGB8, t float64) RGB8 {
	t = clamp(t, 0, 1)
	return RGB8{
		R: uint8(lerp(float64(a.R), float64(b.R), t) + 0.5),
		G: uint8(lerp(float64(a.G), float64(b.G), t) + 0.5),
		B: uint8(lerp(float64(a.B), float64(b.B), t) + 0.5),
	}
}

func hash32(x, y, seed uint32) uint32 {
	h := x*0x9e3779b1 ^ y*0x85ebca77 ^ seed*0xc2b2ae3d
	h ^= h >> 16
	h *= 0x7feb352d
	h ^= h >> 15
	h *= 0x846ca68b
	h ^= h >> 16
	return h
}

// thinSeeds is a deterministic Poisson-style reduction. All candidates are
// ranked by a fixed hash and accepted only when they clear neighbours, which
// removes dense mats without making the selection flicker over time.
func thinSeeds(view View, rawPitch float64) []seed {
	const margin = 3.0
	var raw []seed
	for row, y := 0, margin; y < float64(CanvasHeight)-margin; row, y = row+1, y+rawPitch {
		for col, x := 0, margin; x < float64(CanvasWidth)-margin; col, x = col+1, x+rawPitch {
			p := Vec2{X: x, Y: y}
			raw = append(raw, seed{
				key: uint64(row)<<32 | uint64(uint32(col)),
				row: row, col: col, screen: p,
				priority: hash32(uint32(row), uint32(col), uint32(view.Spacing*101)),
			})
		}
	}
	sort.SliceStable(raw, func(i, j int) bool { return raw[i].priority < raw[j].priority })

	minDist := view.Spacing * 0.76
	cell := minDist
	buckets := map[[2]int][]Vec2{}
	accepted := make([]seed, 0, len(raw)/2)
	for _, s := range raw {
		cx, cy := int(s.screen.X/cell), int(s.screen.Y/cell)
		ok := true
		for yy := cy - 1; yy <= cy+1 && ok; yy++ {
			for xx := cx - 1; xx <= cx+1 && ok; xx++ {
				for _, q := range buckets[[2]int{xx, yy}] {
					if q.Sub(s.screen).Length() < minDist {
						ok = false
						break
					}
				}
			}
		}
		if ok {
			accepted = append(accepted, s)
			buckets[[2]int{cx, cy}] = append(buckets[[2]int{cx, cy}], s.screen)
		}
	}
	sort.Slice(accepted, func(i, j int) bool {
		if accepted[i].screen.Y == accepted[j].screen.Y {
			return accepted[i].screen.X < accepted[j].screen.X
		}
		return accepted[i].screen.Y < accepted[j].screen.Y
	})
	return accepted
}
