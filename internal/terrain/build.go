package terrain

import (
	"math"

	"terrainrelief/internal/mathutil"
)

var sunDirection = [3]float64{-0.46, 0.78, 0.42}

func New() *Terrain {
	dx := WorldWidth / float64(GridWidth-1)
	dz := WorldDepth / float64(GridHeight-1)
	t := &Terrain{
		Verts: make([]Vertex, GridWidth*GridHeight),
		DX:    dx,
		DZ:    dz,
	}
	heights := make([]float64, len(t.Verts))
	gradX := make([]float64, len(t.Verts))
	gradZ := make([]float64, len(t.Verts))

	for row := 0; row < GridHeight; row++ {
		z := WorldDepth/2 - float64(row)*dz
		for col := 0; col < GridWidth; col++ {
			i := row*GridWidth + col
			x := -WorldWidth/2 + float64(col)*dx
			h := ElevationAt(x, z)
			lon, lat := GeoFromWorld(x, z)
			heights[i] = h
			t.Verts[i] = Vertex{X: x, Y: h * VerticalExp, Z: z, Height: h, Lon: lon, Lat: lat}
		}
	}

	for row := 0; row < GridHeight; row++ {
		for col := 0; col < GridWidth; col++ {
			i := row*GridWidth + col
			left, right := i, i
			if col > 0 {
				left = i - 1
			}
			if col+1 < GridWidth {
				right = i + 1
			}
			north, south := i, i
			if row > 0 {
				north = i - GridWidth
			}
			if row+1 < GridHeight {
				south = i + GridWidth
			}
			gradX[i] = (heights[right] - heights[left]) / (float64(right-left) * dx)
			gradZ[i] = (heights[north] - heights[south]) / (float64(south-north) / float64(GridWidth) * dz)
		}
	}

	t.integrateSurface(gradX, gradZ)
	for i := range t.Verts {
		v := &t.Verts[i]
		v.GradientEast = gradX[i]
		v.GradientNorth = gradZ[i]
		v.Slope = slopeFromGradients(gradX[i], gradZ[i], VerticalExp)
		v.NX, v.NY, v.NZ = surfaceNormal(gradX[i], gradZ[i], VerticalExp)
		v.Land = LandnessAt(v.X, v.Z)
	}
	t.castShadows(heights)
	t.Indices = make([]uint32, 0, (GridWidth-1)*(GridHeight-1)*6)
	for row := 0; row+1 < GridHeight; row++ {
		for col := 0; col+1 < GridWidth; col++ {
			a := uint32(row*GridWidth + col)
			b := a + 1
			c := a + GridWidth
			d := c + 1
			t.Indices = append(t.Indices, a, b, d, a, d, c)
		}
	}
	return t
}

func (t *Terrain) integrateSurface(gradX, gradZ []float64) {
	centerCol := GridWidth / 2
	centerRow := GridHeight / 2
	surfU := make([]float64, len(t.Verts))
	surfV := make([]float64, len(t.Verts))
	secX := make([]float64, len(t.Verts))
	secZ := make([]float64, len(t.Verts))
	for i := range t.Verts {
		secX[i] = math.Hypot(1, gradX[i]*VerticalExp)
		secZ[i] = math.Hypot(1, gradZ[i]*VerticalExp)
	}
	for row := 0; row < GridHeight; row++ {
		base := row * GridWidth
		for col := centerCol + 1; col < GridWidth; col++ {
			i := base + col
			surfU[i] = surfU[i-1] + t.DX*secX[i]
		}
		for col := centerCol - 1; col >= 0; col-- {
			i := base + col
			surfU[i] = surfU[i+1] - t.DX*secX[i]
		}
	}
	for col := 0; col < GridWidth; col++ {
		for row := centerRow - 1; row >= 0; row-- {
			i := row*GridWidth + col
			surfV[i] = surfV[i+GridWidth] + t.DZ*secZ[i]
		}
		for row := centerRow + 1; row < GridHeight; row++ {
			i := row*GridWidth + col
			surfV[i] = surfV[i-GridWidth] - t.DZ*secZ[i]
		}
	}
	for i := range t.Verts {
		v := &t.Verts[i]
		u, vv := BaseUV(v.X, v.Z)
		v.SurfaceU = surfU[i]
		v.SurfaceV = surfV[i]
		v.TexU = u + 0.94*(surfU[i]-v.X)/WorldWidth
		v.TexV = vv - 0.94*(surfV[i]-v.Z)/WorldDepth
	}
}

func (t *Terrain) castShadows(heights []float64) {
	length := math.Hypot(sunDirection[0], sunDirection[2])
	lx, lz := sunDirection[0]/length, sunDirection[2]/length
	ly := sunDirection[1] / length
	for i := range t.Verts {
		v := &t.Verts[i]
		v.Shadow = 1
		if v.Land < 0.35 || v.Height < 0 {
			continue
		}
		originY := v.Y + 8
		for step := 1; step <= 42; step++ {
			distance := float64(step) * 58
			sx := v.X + lx*distance
			sz := v.Z + lz*distance
			if math.Abs(sx) > WorldWidth/2 || math.Abs(sz) > WorldDepth/2 {
				break
			}
			rayY := originY + ly*distance
			groundY := t.sampleSceneHeight(heights, sx, sz)
			if groundY > rayY {
				v.Shadow = 0.16
				break
			}
		}
	}
}

func (t *Terrain) sampleSceneHeight(heights []float64, x, z float64) float64 {
	col := (x + WorldWidth/2) / t.DX
	row := (WorldDepth/2 - z) / t.DZ
	col = mathutil.Clamp(col, 0, float64(GridWidth-1)-1e-6)
	row = mathutil.Clamp(row, 0, float64(GridHeight-1)-1e-6)
	c0, r0 := int(col), int(row)
	fx, fz := col-float64(c0), row-float64(r0)
	i := r0*GridWidth + c0
	a := heights[i]
	b := heights[i+1]
	c := heights[i+GridWidth]
	d := heights[i+GridWidth+1]
	h := mathutil.Lerp(mathutil.Lerp(a, b, fx), mathutil.Lerp(c, d, fx), fz)
	return h * VerticalExp
}

func (t *Terrain) SampleSurface(x, z float64) (Vertex, float64, float64) {
	col := (x + WorldWidth/2) / t.DX
	row := (WorldDepth/2 - z) / t.DZ
	col = mathutil.Clamp(col, 0, float64(GridWidth-1)-1e-6)
	row = mathutil.Clamp(row, 0, float64(GridHeight-1)-1e-6)
	c0, r0 := int(col), int(row)
	fx, fz := col-float64(c0), row-float64(r0)
	i := r0*GridWidth + c0
	weights := [4]float64{
		(1 - fx) * (1 - fz),
		fx * (1 - fz),
		(1 - fx) * fz,
		fx * fz,
	}
	ids := [4]int{i, i + 1, i + GridWidth, i + GridWidth + 1}
	var out Vertex
	for k, id := range ids {
		v := t.Verts[id]
		w := weights[k]
		out.X += v.X * w
		out.Y += v.Y * w
		out.Z += v.Z * w
		out.NX += v.NX * w
		out.NY += v.NY * w
		out.NZ += v.NZ * w
		out.SurfaceU += v.SurfaceU * w
		out.SurfaceV += v.SurfaceV * w
		out.TexU += v.TexU * w
		out.TexV += v.TexV * w
		out.Height += v.Height * w
		out.Slope += v.Slope * w
		out.Land += v.Land * w
		out.Shadow += v.Shadow * w
		out.GradientEast += v.GradientEast * w
		out.GradientNorth += v.GradientNorth * w
	}
	l := math.Sqrt(out.NX*out.NX + out.NY*out.NY + out.NZ*out.NZ)
	if l > 0 {
		out.NX, out.NY, out.NZ = out.NX/l, out.NY/l, out.NZ/l
	}
	return out, fx, fz
}
