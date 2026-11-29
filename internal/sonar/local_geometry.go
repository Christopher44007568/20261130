package sonar

import "math"

func localGeometry(points []Point, radius float64) ([][3]float64, []int, []float64) {
	normals := make([][3]float64, len(points))
	neighbours := make([]int, len(points))
	planarity := make([]float64, len(points))
	for i := range normals {
		normals[i] = [3]float64{0, 0, 1}
	}
	if len(points) == 0 {
		return normals, neighbours, planarity
	}
	cell := radius
	bins := make(map[[3]int][]int, len(points))
	for i, p := range points {
		key := [3]int{
			int(math.Floor(p.X / cell)),
			int(math.Floor(p.Y / cell)),
			int(math.Floor(p.Z / cell)),
		}
		bins[key] = append(bins[key], i)
	}

	const sampleCap = 64
	near := make([]int, 0, sampleCap)
	for i, p := range points {
		cx := int(math.Floor(p.X / cell))
		cy := int(math.Floor(p.Y / cell))
		cz := int(math.Floor(p.Z / cell))
		near = near[:0]
		seen := 0
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				for dz := -1; dz <= 1; dz++ {
					for _, j := range bins[[3]int{cx + dx, cy + dy, cz + dz}] {
						if i == j {
							continue
						}
						q := points[j]
						d2 := (p.X-q.X)*(p.X-q.X) + (p.Y-q.Y)*(p.Y-q.Y) + (p.Z-q.Z)*(p.Z-q.Z)
						if d2 <= radius*radius {
							seen++
							if len(near) < sampleCap {
								near = append(near, j)
							}
						}
					}
				}
			}
		}
		neighbours[i] = minInt(seen, 24)
		if len(near) < 4 {
			continue
		}
		var mean [3]float64
		for _, j := range near {
			mean[0] += points[j].X
			mean[1] += points[j].Y
			mean[2] += points[j].Z
		}
		n := float64(len(near))
		mean[0] /= n
		mean[1] /= n
		mean[2] /= n
		var cov [3][3]float64
		for _, j := range near {
			dx := points[j].X - mean[0]
			dy := points[j].Y - mean[1]
			dz := points[j].Z - mean[2]
			cov[0][0] += dx * dx
			cov[0][1] += dx * dy
			cov[0][2] += dx * dz
			cov[1][1] += dy * dy
			cov[1][2] += dy * dz
			cov[2][2] += dz * dz
		}
		for r := 0; r < 3; r++ {
			for c := r; c < 3; c++ {
				cov[r][c] /= n
				cov[c][r] = cov[r][c]
			}
		}
		values, vectors := symmetricEigen(cov)
		smallestIndex := 0
		for k := 1; k < 3; k++ {
			if values[k] < values[smallestIndex] {
				smallestIndex = k
			}
		}
		normal := [3]float64{
			vectors[0][smallestIndex],
			vectors[1][smallestIndex],
			vectors[2][smallestIndex],
		}
		length := math.Sqrt(normal[0]*normal[0] + normal[1]*normal[1] + normal[2]*normal[2])
		if length > 1e-12 {
			normal[0] /= length
			normal[1] /= length
			normal[2] /= length
			if normal[2] < 0 {
				normal[0], normal[1], normal[2] = -normal[0], -normal[1], -normal[2]
			}
			normals[i] = normal
		}
		largest := math.Max(values[0], math.Max(values[1], values[2]))
		smallest := math.Min(values[0], math.Min(values[1], values[2]))
		middle := values[0] + values[1] + values[2] - largest - smallest
		if largest > 1e-12 {
			planarity[i] = clamp01((middle - smallest) / largest)
		}
	}
	return normals, neighbours, planarity
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// symmetricEigen uses Jacobi rotations. The returned vectors are columns.
func symmetricEigen(a [3][3]float64) ([3]float64, [3][3]float64) {
	v := [3][3]float64{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	for iter := 0; iter < 32; iter++ {
		p, q := 0, 1
		largest := math.Abs(a[0][1])
		if math.Abs(a[0][2]) > largest {
			p, q, largest = 0, 2, math.Abs(a[0][2])
		}
		if math.Abs(a[1][2]) > largest {
			p, q, largest = 1, 2, math.Abs(a[1][2])
		}
		if largest < 1e-12 {
			break
		}
		app, aqq, apq := a[p][p], a[q][q], a[p][q]
		theta := 0.5 * math.Atan2(2*apq, aqq-app)
		c, s := math.Cos(theta), math.Sin(theta)
		for k := 0; k < 3; k++ {
			if k == p || k == q {
				continue
			}
			akp, akq := a[k][p], a[k][q]
			a[k][p] = c*akp - s*akq
			a[k][q] = s*akp + c*akq
			a[p][k], a[q][k] = a[k][p], a[k][q]
		}
		a[p][p] = c*c*app - 2*s*c*apq + s*s*aqq
		a[q][q] = s*s*app + 2*s*c*apq + c*c*aqq
		a[p][q], a[q][p] = 0, 0
		for k := 0; k < 3; k++ {
			vkp, vkq := v[k][p], v[k][q]
			v[k][p] = c*vkp - s*vkq
			v[k][q] = s*vkp + c*vkq
		}
	}
	return [3]float64{a[0][0], a[1][1], a[2][2]}, v
}
