package main

import "math"

// Hit records the closest surface intersected by a camera ray.
type Hit struct {
	T      float64
	Point  Vec3
	Bary   [3]float64
	TriIdx int
	Comp   Component
}

// RayTrace finds the nearest triangle hit. Per-component AABBs reject most
// triangles before the exact Moller-Trumbore test, which keeps full
// per-pixel ray casting fast using only the standard library.
func RayTrace(mesh *Mesh, origin, dir Vec3) (Hit, bool) {
	inv := Vec3{1 / dir.X, 1 / dir.Y, 1 / dir.Z}
	best := Hit{T: math.Inf(1)}
	found := false
	for c := Component(0); c < CompCount; c++ {
		if _, _, ok := mesh.Box[c].Intersect(origin, inv); !ok {
			continue
		}
		for i := range mesh.Tris {
			tri := &mesh.Tris[i]
			if tri.Comp != c {
				continue
			}
			h, ok := intersectTri(tri, origin, dir)
			if ok && h.T < best.T {
				best = h
				best.TriIdx = i
				best.Comp = tri.Comp
				found = true
			}
		}
	}
	return best, found
}

func intersectTri(tri *Triangle, origin, dir Vec3) (Hit, bool) {
	const eps = 1e-9
	e1 := tri.V[1].Sub(tri.V[0])
	e2 := tri.V[2].Sub(tri.V[0])
	p := dir.Cross(e2)
	det := e1.Dot(p)
	if math.Abs(det) < eps {
		return Hit{}, false
	}
	invDet := 1 / det
	s := origin.Sub(tri.V[0])
	u := s.Dot(p) * invDet
	if u < 0 || u > 1 {
		return Hit{}, false
	}
	q := s.Cross(e1)
	v := dir.Dot(q) * invDet
	if v < 0 || u+v > 1 {
		return Hit{}, false
	}
	t := e2.Dot(q) * invDet
	if t <= eps {
		return Hit{}, false
	}
	point := origin.Add(dir.Scale(t))
	return Hit{
		T:     t,
		Point: point,
		Bary:  [3]float64{1 - u - v, u, v},
		Comp:  tri.Comp,
	}, true
}

// SurfaceMap stores the back-projected thermal result on the mesh.
// Each vertex accumulates an area-weighted average of camera measurements;
// vertices never seen by the camera stay unmapped and render gray, so the
// back of a device can never inherit front-face temperatures.
type SurfaceMap struct {
	Temp      []float64
	Weight    []float64
	Mapped    []bool
	HitPixels int
	BackHits  int // hits whose face normal points away from the camera
	MinC      float64
	MaxC      float64
	// HitPoint / HitTemp keep every sub-pixel camera hit for dense volume
	// seeding; vertex splats alone leave grid-aligned gaps on flat walls.
	HitPoint []Vec3
	HitTemp  []float64
	HitComp  []Component
}

func NewSurfaceMap(vertexCount int) *SurfaceMap {
	return &SurfaceMap{
		Temp:   make([]float64, vertexCount),
		Weight: make([]float64, vertexCount),
		Mapped: make([]bool, vertexCount),
		MinC:   math.Inf(1),
		MaxC:   math.Inf(-1),
	}
}

// RecordHit stores a camera measurement for later voxel seeding.
func (sm *SurfaceMap) RecordHit(p Vec3, t float64, comp Component) {
	sm.HitPoint = append(sm.HitPoint, p)
	sm.HitTemp = append(sm.HitTemp, t)
	sm.HitComp = append(sm.HitComp, comp)
}

// VertexTemp returns the interpolated back-projected temperature at a
// fragment and whether all contributing vertices were camera-visible.
func (sm *SurfaceMap) VertexTemp(tri *Triangle, triIdx int, bary [3]float64) (float64, bool) {
	base := triIdx * 3
	t, wsum := 0.0, 0.0
	for k := 0; k < 3; k++ {
		idx := base + k
		if !sm.Mapped[idx] {
			return 0, false
		}
		t += sm.Temp[idx] * bary[k]
		wsum += bary[k]
	}
	return t / wsum, true
}
