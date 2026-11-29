package toolpath

import "math"

func analyzePath(points []Point, fixtures []Fixture) {
	for i := range points {
		axis, tangent := orientationAt(points, i)
		points[i].Ax = axis.X
		points[i].Ay = axis.Y
		points[i].Az = axis.Z
		if i > 0 {
			prev := points[i-1]
			points[i].Distance = prev.Distance +
				math.Sqrt(math.Pow(points[i].X-prev.X, 2)+
					math.Pow(points[i].Y-prev.Y, 2)+
					math.Pow(points[i].Z-prev.Z, 2))
		}
		points[i].Clearance = distanceToFixtures(points[i], fixtures)
		if math.Hypot(tangent.X, tangent.Y) > 0.5 && points[i].Rapid {
			points[i].CutDir = 0
		}
	}
}

func collectGouges(points []Point) []Gouge {
	gouges := make([]Gouge, 0, 4)
	for i, point := range points {
		if point.Rapid || point.Gouge < 0.25 {
			continue
		}
		if len(gouges) > 0 && i-gouges[len(gouges)-1].Index < 6 {
			last := &gouges[len(gouges)-1]
			if point.Gouge > last.Depth {
				last.Index = i
				last.X = point.X
				last.Y = point.Y
				last.Z = surfaceZ(point.X, point.Y) + 0.18
				last.Depth = point.Gouge
				last.Radius = math.Max(3.2, toolRadius+0.8)
				last.Pass = point.Pass
			}
			continue
		}
		gouges = append(gouges, Gouge{
			Index:  i,
			X:      point.X,
			Y:      point.Y,
			Z:      surfaceZ(point.X, point.Y) + 0.18,
			Depth:  point.Gouge,
			Radius: math.Max(3.2, toolRadius+0.8),
			Pass:   point.Pass,
		})
	}
	return gouges
}

func collectSharpTurns(points []Point) []SharpTurn {
	turns := make([]SharpTurn, 0, 4)
	for i := 2; i < len(points)-2; i++ {
		incoming := Vec3{points[i].X - points[i-2].X, points[i].Y - points[i-2].Y, 0}
		outgoing := Vec3{points[i+2].X - points[i].X, points[i+2].Y - points[i].Y, 0}
		angle := headingAngle(incoming, outgoing)
		if angle < 62 {
			continue
		}

		axisA := Vec3{points[i-1].Ax, points[i-1].Ay, points[i-1].Az}
		axisB := Vec3{points[i+1].Ax, points[i+1].Ay, points[i+1].Az}
		swing := vectorAngle(axisA, axisB)
		localLength := math.Hypot(points[i+1].X-points[i-1].X, points[i+1].Y-points[i-1].Y)
		radius := math.Max(0.8, math.Min(3.6, localLength*0.09))

		if len(turns) > 0 && i-turns[len(turns)-1].Index < 7 {
			last := &turns[len(turns)-1]
			if angle > last.Angle {
				last.Index = i
				last.X = points[i].X
				last.Y = points[i].Y
				last.Z = points[i].Z
				last.Angle = angle
				last.AxisSwing = math.Max(last.AxisSwing, swing)
				last.Radius = radius
				last.Pass = points[i].Pass
			}
			continue
		}
		turns = append(turns, SharpTurn{
			Index:     i,
			X:         points[i].X,
			Y:         points[i].Y,
			Z:         points[i].Z,
			Angle:     angle,
			AxisSwing: swing,
			Radius:    radius,
			Pass:      points[i].Pass,
		})
	}
	return turns
}

func buildSurface(points []Point) Surface {
	const nx = 31
	const ny = 19
	surface := Surface{
		Nx:       nx,
		Ny:       ny,
		Vertices: make([]SurfaceVertex, 0, nx*ny),
	}
	for iy := 0; iy < ny; iy++ {
		y := -55.5 + 111.0*float64(iy)/float64(ny-1)
		for ix := 0; ix < nx; ix++ {
			x := -104.5 + 209.0*float64(ix)/float64(nx-1)
			nearest := math.Inf(1)
			cutDir := 0
			for _, point := range points {
				if point.Rapid {
					continue
				}
				distance := math.Hypot(point.X-x, point.Y-y)
				if distance < nearest {
					nearest = distance
					cutDir = point.CutDir
				}
			}
			engaged := math.Max(0, math.Min(1, 1-nearest/7.0))
			if nearest > 6.6 {
				cutDir = 0
				engaged = 0
			}
			normal := surfaceNormal(x, y)
			surface.Vertices = append(surface.Vertices, SurfaceVertex{
				X:       x,
				Y:       y,
				Z:       surfaceZ(x, y),
				CutDir:  cutDir,
				Engaged: math.Round(engaged*1000) / 1000,
				Nx:      normal.X,
				Ny:      normal.Y,
				Nz:      normal.Z,
			})
		}
	}
	return surface
}
