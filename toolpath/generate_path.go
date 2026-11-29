package toolpath

import "math"

func rawPath() []Point {
	points := make([]Point, 0, 760)
	rowStep := (2 * cutHalfY) / float64(passCount-1)

	for pass := 0; pass < passCount; pass++ {
		y := -cutHalfY + float64(pass)*rowStep
		dir := 1
		if pass%2 == 1 {
			dir = -1
		}

		const samples = 72
		for sample := 0; sample <= samples; sample++ {
			t := float64(sample) / samples
			x := -cutHalfX + 2*cutHalfX*t
			if dir < 0 {
				x = cutHalfX - 2*cutHalfX*t
			}
			intended := surfaceZ(x, y) + 0.45
			gouge := gougeAt(pass, t)
			points = append(points, Point{
				X:      x,
				Y:      y,
				Z:      intended - gouge,
				Pass:   pass,
				CutDir: dir,
				Gouge:  gouge,
				Nx:     0,
				Ny:     0,
				Nz:     1,
			})
		}

		if pass < passCount-1 {
			nextY := -cutHalfY + float64(pass+1)*rowStep
			side := 1.0
			if dir < 0 {
				side = -1.0
			}
			points = appendLink(points, side, y, nextY, pass)
		}
	}
	return points
}

func appendLink(points []Point, side, fromY, toY float64, pass int) []Point {
	last := points[len(points)-1]
	highZ := math.Max(last.Z, surfaceZ(side*cutHalfX, toY)+0.45) + 6.4

	if pass == 3 {
		cornerX := side * (cutHalfX + 12)
		points = append(points, Point{X: last.X, Y: last.Y, Z: highZ, Pass: pass, Rapid: true, Nz: 1})
		for step := 1; step <= 4; step++ {
			t := float64(step) / 4
			points = append(points, Point{
				X: last.X + (cornerX-last.X)*t, Y: last.Y, Z: highZ,
				Pass: pass, Rapid: true, Nz: 1,
			})
		}
		for step := 1; step <= 4; step++ {
			t := float64(step) / 4
			points = append(points, Point{
				X: cornerX, Y: last.Y + (toY-last.Y)*t, Z: highZ,
				Pass: pass, Rapid: true, Nz: 1,
			})
		}
		for step := 1; step <= 2; step++ {
			t := float64(step) / 2
			points = append(points, Point{
				X: cornerX + (side*cutHalfX-cornerX)*t, Y: toY, Z: highZ,
				Pass: pass, Rapid: true, Nz: 1,
			})
		}
		return points
	}

	midY := (fromY + toY) / 2
	radius := math.Abs(toY-fromY) / 2
	points = append(points, Point{
		X: last.X, Y: last.Y, Z: highZ, Pass: pass, Rapid: true, Nz: 1,
	})
	for step := 1; step <= 16; step++ {
		angle := math.Pi * float64(step) / 17
		points = append(points, Point{
			X:     side * (cutHalfX + radius*math.Sin(angle)),
			Y:     midY - radius*math.Cos(angle),
			Z:     highZ,
			Pass:  pass,
			Rapid: true,
			Nx:    0,
			Ny:    0,
			Nz:    1,
		})
	}
	return points
}

func gougeAt(pass int, t float64) float64 {
	switch pass {
	case 2:
		return 1.15 * math.Exp(-math.Pow((t-0.31)/0.035, 2))
	case 6:
		return 0.82 * math.Exp(-math.Pow((t-0.74)/0.038, 2))
	default:
		return 0
	}
}

func protectFixtures(points []Point, fixtures []Fixture) {
	const buffer = 5.0
	for i := range points {
		p := &points[i]
		required := 0.0
		for _, fixture := range fixtures {
			reach := toolRadius + toolClear + buffer
			insideXY := p.X >= fixture.Box.Min.X-reach &&
				p.X <= fixture.Box.Max.X+reach &&
				p.Y >= fixture.Box.Min.Y-reach &&
				p.Y <= fixture.Box.Max.Y+reach
			if insideXY {
				required = math.Max(required, fixture.Box.Max.Z+toolRadius+toolClear+0.7)
			}
		}
		if required > p.Z {
			p.Z = required
			p.Rapid = true
			p.Lifted = true
			p.Gouge = 0
		}
	}
}

func orientationAt(points []Point, i int) (Vec3, Vec3) {
	p := points[i]
	n := surfaceNormal(p.X, p.Y)
	tangent := Vec3{X: 1}
	switch {
	case i == 0 && len(points) > 1:
		tangent = sub(Vec3{points[1].X, points[1].Y, 0}, Vec3{p.X, p.Y, 0})
	case i == len(points)-1 && i > 0:
		tangent = sub(Vec3{p.X, p.Y, 0}, Vec3{points[i-1].X, points[i-1].Y, 0})
	default:
		tangent = sub(Vec3{points[i+1].X, points[i+1].Y, 0}, Vec3{points[i-1].X, points[i-1].Y, 0})
	}
	tangent = norm(Vec3{tangent.X, tangent.Y, 0})
	side := Vec3{-tangent.Y, tangent.X, 0}
	lead := 0.19
	tilt := 0.10
	if p.Rapid {
		lead = 0.04
		tilt = 0.03
	}
	axis := norm(add(n, add(mul(tangent, lead), mul(side, tilt))))
	if axis.Z < 0 {
		axis = mul(axis, -1)
	}
	return axis, tangent
}

func distanceToFixtures(p Point, fixtures []Fixture) float64 {
	minimum := math.Inf(1)
	for _, fixture := range fixtures {
		distance := pointBoxDistance(Vec3{p.X, p.Y, p.Z}, fixture.Box) - toolRadius
		if distance < minimum {
			minimum = distance
		}
	}
	return minimum
}
