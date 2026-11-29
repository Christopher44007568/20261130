package main

import (
	"math"
	"math/rand"
	"sort"
)

type point3 struct {
	x, y, z float64
}

type volumeBuilder struct {
	volume *Volume
	rng    *rand.Rand
}

func (v *Volume) generate(rng *rand.Rand) {
	builder := &volumeBuilder{volume: v, rng: rng}
	builder.addSpeckle()

	for i := 0; i < 26; i++ {
		angle := rng.Float64() * math.Pi * 2
		dx, dy := math.Cos(angle), math.Sin(angle)
		px, py := -dy, dx
		length := 250 + rng.Float64()*170
		offset := (rng.Float64() - 0.5) * 170
		start := point3{
			x: float64(v.Width)/2 - dx*length/2 + px*offset,
			y: float64(v.Height)/2 - dy*length/2 + py*offset,
			z: 4 + rng.Float64()*float64(v.Depth-8),
		}
		end := point3{
			x: float64(v.Width)/2 + dx*length/2 + px*(offset+(rng.Float64()-0.5)*80),
			y: float64(v.Height)/2 + dy*length/2 + py*(offset+(rng.Float64()-0.5)*80),
			z: 4 + rng.Float64()*float64(v.Depth-8),
		}
		bendA := (rng.Float64() - 0.5) * 200
		bendB := (rng.Float64() - 0.5) * 200
		c0 := point3{
			x: start.x + (end.x-start.x)*0.32 + px*bendA,
			y: start.y + (end.y-start.y)*0.32 + py*bendA,
			z: start.z + (end.z-start.z)*0.35 + (rng.Float64()-0.5)*20,
		}
		c1 := point3{
			x: start.x + (end.x-start.x)*0.69 + px*bendB,
			y: start.y + (end.y-start.y)*0.69 + py*bendB,
			z: start.z + (end.z-start.z)*0.65 + (rng.Float64()-0.5)*20,
		}
		radius := 1.05 + rng.Float64()*1.45
		amplitude := 185 + rng.Float64()*65
		builder.addTube(start, c0, c1, end, radius, amplitude, rng.Float64()*20)

		if i%3 == 0 {
			t := 0.3 + rng.Float64()*0.45
			origin := bezier(start, c0, c1, end, t)
			origin.z = clampFloat(origin.z, 3, float64(v.Depth-4))
			branchAngle := angle + (rng.Float64()-0.5)*2.2
			branchLength := 55 + rng.Float64()*105
			tip := point3{
				x: origin.x + math.Cos(branchAngle)*branchLength,
				y: origin.y + math.Sin(branchAngle)*branchLength,
				z: clampFloat(origin.z+(rng.Float64()-0.5)*30, 2, float64(v.Depth-3)),
			}
			mid := point3{
				x: (origin.x+tip.x)/2 + (rng.Float64()-0.5)*45,
				y: (origin.y+tip.y)/2 + (rng.Float64()-0.5)*45,
				z: (origin.z + tip.z) / 2,
			}
			builder.addTube(origin, mid, mid, tip, radius*0.78, amplitude*0.82, rng.Float64()*20)
		}
	}

	for i := 0; i < 34; i++ {
		builder.addNucleus()
	}
	builder.addKnots()
}

func (b *volumeBuilder) addSpeckle() {
	v := b.volume
	for i := 0; i < 1350; i++ {
		x := 4 + b.rng.Intn(v.Width-8)
		y := 4 + b.rng.Intn(v.Height-8)
		z := 1 + b.rng.Intn(v.Depth-2)
		value := uint8(22 + b.rng.Intn(66))
		v.Fiber[v.index(x, y, z)] = max(v.Fiber[v.index(x, y, z)], value)
		if b.rng.Float64() < 0.23 {
			v.Nuclei[v.index(x, y, z)] = max(v.Nuclei[v.index(x, y, z)], value/2)
		}
	}
}

func (b *volumeBuilder) addTube(p0, c0, c1, p3 point3, radius, amplitude, phase float64) {
	curveLength := hypot3(p3.x-p0.x, p3.y-p0.y, p3.z-p0.z)
	steps := clampInt(int(curveLength/0.8), 120, 760)
	zRadius := 0.82 + radius*0.22

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		p := bezier(p0, c0, c1, p3, t)
		width := radius * (0.88 + 0.14*math.Sin(t*21+phase))
		fade := 0.82 + 0.18*math.Sin(t*13.7+phase*1.7)
		if t < 0.04 {
			fade *= 0.45 + 0.55*(t/0.04)
		}
		if t > 0.96 {
			fade *= 0.45 + 0.55*((1-t)/0.04)
		}
		b.paintFiber(p, width, zRadius, amplitude*fade)
	}
}

func bezier(p0, c0, c1, p3 point3, t float64) point3 {
	u := 1 - t
	a, bb, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
	return point3{
		x: a*p0.x + bb*c0.x + c*c1.x + d*p3.x,
		y: a*p0.y + bb*c0.y + c*c1.y + d*p3.y,
		z: a*p0.z + bb*c0.z + c*c1.z + d*p3.z,
	}
}

func (b *volumeBuilder) paintFiber(center point3, radius, zRadius, amplitude float64) {
	v := b.volume
	extent := int(math.Ceil(radius*2.3)) + 1
	zExtent := int(math.Ceil(zRadius*2.3)) + 1
	x0, x1 := clampInt(int(center.x)-extent, 0, v.Width-1), clampInt(int(center.x)+extent, 0, v.Width-1)
	y0, y1 := clampInt(int(center.y)-extent, 0, v.Height-1), clampInt(int(center.y)+extent, 0, v.Height-1)
	z0, z1 := clampInt(int(center.z)-zExtent, 0, v.Depth-1), clampInt(int(center.z)+zExtent, 0, v.Depth-1)
	xyScale := 2 * radius * radius
	zScale := 2 * zRadius * zRadius

	for z := z0; z <= z1; z++ {
		dz := float64(z) - center.z
		for y := y0; y <= y1; y++ {
			dy := float64(y) - center.y
			for x := x0; x <= x1; x++ {
				dx := float64(x) - center.x
				q := (dx*dx+dy*dy)/xyScale + dz*dz/zScale
				if q > 7.2 {
					continue
				}
				core := math.Exp(-q)
				halo := 0.13 * math.Exp(-q*0.22)
				value := uint8(clampFloat(amplitude*(core+halo), 0, 255))
				idx := v.index(x, y, z)
				if value > v.Fiber[idx] {
					v.Fiber[idx] = value
				}
			}
		}
	}
}

func (b *volumeBuilder) addNucleus() {
	v := b.volume
	center := point3{
		x: 18 + b.rng.Float64()*float64(v.Width-36),
		y: 18 + b.rng.Float64()*float64(v.Height-36),
		z: 5 + b.rng.Float64()*float64(v.Depth-10),
	}
	rx := 6.5 + b.rng.Float64()*5.5
	ry := 5.0 + b.rng.Float64()*5.0
	rz := 4.2 + b.rng.Float64()*3.8
	angle := b.rng.Float64() * math.Pi
	cosA, sinA := math.Cos(angle), math.Sin(angle)
	amplitude := 150 + b.rng.Float64()*82
	phase := b.rng.Float64() * 12
	texture := 0.68 + b.rng.Float64()*0.32

	xExtent, yExtent := int(rx*1.45)+2, int(ry*1.45)+2
	zExtent := int(rz*1.35) + 2
	for z := clampInt(int(center.z)-zExtent, 0, v.Depth-1); z <= clampInt(int(center.z)+zExtent, 0, v.Depth-1); z++ {
		dz := (float64(z) - center.z) / rz
		for y := clampInt(int(center.y)-yExtent, 0, v.Height-1); y <= clampInt(int(center.y)+yExtent, 0, v.Height-1); y++ {
			dy := float64(y) - center.y
			for x := clampInt(int(center.x)-xExtent, 0, v.Width-1); x <= clampInt(int(center.x)+xExtent, 0, v.Width-1); x++ {
				dx := float64(x) - center.x
				u := (dx*cosA + dy*sinA) / rx
				w := (-dx*sinA + dy*cosA) / ry
				dist := u*u + w*w + dz*dz
				edge := 1 + 0.1*math.Sin(dx*0.8+phase) + 0.07*math.Sin(dy*1.1-phase)
				if dist > edge*1.45 {
					continue
				}
				falloff := math.Pow(math.Max(0, 1-dist/(edge*1.45)), 0.42)
				textureValue := 0.82 + 0.18*math.Sin(dx*1.7+dy*1.3+dz*4+phase)
				value := uint8(clampFloat(amplitude*falloff*(0.76+0.24*texture)*textureValue, 0, 255))
				idx := v.index(x, y, z)
				if value > v.Nuclei[idx] {
					v.Nuclei[idx] = value
				}
			}
		}
	}

	// A small, bright nucleolus provides a depth cue without blooming over the
	// surrounding cells.
	for z := clampInt(int(center.z)-2, 0, v.Depth-1); z <= clampInt(int(center.z)+2, 0, v.Depth-1); z++ {
		for y := clampInt(int(center.y)-2, 0, v.Height-1); y <= clampInt(int(center.y)+2, 0, v.Height-1); y++ {
			for x := clampInt(int(center.x)-2, 0, v.Width-1); x <= clampInt(int(center.x)+2, 0, v.Width-1); x++ {
				dx, dy, dz := float64(x)-center.x-1, float64(y)-center.y, float64(z)-center.z
				if dx*dx+dy*dy+dz*dz < 4.2 {
					idx := v.index(x, y, z)
					v.Nuclei[idx] = max(v.Nuclei[idx], 245)
				}
			}
		}
	}
}

func (b *volumeBuilder) addKnots() {
	v := b.volume
	for i := 0; i < 22; i++ {
		x := 10 + b.rng.Intn(v.Width-20)
		y := 10 + b.rng.Intn(v.Height-20)
		z := 2 + b.rng.Intn(v.Depth-4)
		for dz := -1; dz <= 1; dz++ {
			for dy := -1; dy <= 1; dy++ {
				for dx := -1; dx <= 1; dx++ {
					if dx*dx+dy*dy+dz*dz > 2 {
						continue
					}
					idx := v.index(clampInt(x+dx, 0, v.Width-1), clampInt(y+dy, 0, v.Height-1), clampInt(z+dz, 0, v.Depth-1))
					v.Fiber[idx] = max(v.Fiber[idx], 250)
				}
			}
		}
	}
}

func (v *Volume) buildProjections() {
	for y := 0; y < v.Height; y++ {
		for x := 0; x < v.Width; x++ {
			var maxF, maxN uint8
			var weightedDepth, weightSum float64
			for z := 0; z < v.Depth; z++ {
				idx := v.index(x, y, z)
				f, n := float64(v.Fiber[idx]), float64(v.Nuclei[idx])
				if v.Fiber[idx] > maxF {
					maxF = v.Fiber[idx]
				}
				if v.Nuclei[idx] > maxN {
					maxN = v.Nuclei[idx]
				}
				w := math.Pow(math.Max(f, n*0.92)/255, 2.1)
				weightedDepth += float64(z) * w
				weightSum += w
			}
			plane := v.planeIndex(x, y)
			v.MIPFiber[plane] = maxF
			v.MIPNuclei[plane] = maxN
			if weightSum > 1e-5 {
				v.DepthMap[plane] = float32(weightedDepth / weightSum / float64(v.Depth-1))
				v.Strength[plane] = uint8(clampFloat(math.Max(float64(maxF), float64(maxN)*0.86), 0, 255))
			}
		}
	}
}

func (v *Volume) findHotspots() {
	type candidate struct {
		x, y  int
		score float64
	}
	candidates := make([]candidate, 0, 2000)
	for y := 8; y < v.Height-8; y += 3 {
		for x := 8; x < v.Width-8; x += 3 {
			plane := v.planeIndex(x, y)
			score := math.Max(float64(v.MIPFiber[plane]), float64(v.MIPNuclei[plane])*0.82)
			if score < 170 {
				continue
			}
			candidates = append(candidates, candidate{x: x, y: y, score: score})
		}
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].score > candidates[j].score })

	chosen := make([]candidate, 0, 5)
	for _, c := range candidates {
		if len(chosen) >= 5 {
			break
		}
		tooClose := false
		for _, existing := range chosen {
			dx, dy := float64(c.x-existing.x), float64(c.y-existing.y)
			if dx*dx+dy*dy < 55*55 {
				tooClose = true
				break
			}
		}
		if !tooClose {
			chosen = append(chosen, c)
		}
	}

	v.Hotspots = make([]Hotspot, 0, len(chosen))
	for _, c := range chosen {
		plane := v.planeIndex(c.x, c.y)
		v.Hotspots = append(v.Hotspots, Hotspot{
			X:    (float64(c.x) + 0.5) / float64(v.Width),
			Y:    (float64(c.y) + 0.5) / float64(v.Height),
			Z:    float64(v.DepthMap[plane]),
			Peak: c.score / 255,
		})
	}
}
