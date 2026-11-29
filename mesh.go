package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
)

type MeshVertex struct {
	P    Vec3
	N    Vec3
	Heat float64
}

type MeshTriangle struct {
	I, J, K int
	Heat    float64
}

type TubeMesh struct {
	Vertices       []MeshVertex
	Triangles      []MeshTriangle
	Rings          int
	RadialSegments int
	CableRadius    float64
}

func BuildTubeMesh(path *CablePath, radius, step float64, radial int) *TubeMesh {
	if radial < 8 {
		radial = 8
	}
	rings := path.Resample(step)
	if len(rings) < 2 {
		return &TubeMesh{RadialSegments: radial, CableRadius: radius}
	}
	mesh := &TubeMesh{
		Rings: len(rings), RadialSegments: radial, CableRadius: radius,
		Vertices:  make([]MeshVertex, 0, len(rings)*radial+2*radial+2),
		Triangles: make([]MeshTriangle, 0, 2*(len(rings)-1)*radial+2*radial),
	}
	normal := initialNormal(rings[0].T)
	for i, s := range rings {
		if i > 0 {
			normal = transportNormal(normal, rings[i-1].T, s.T)
		}
		binormal := s.T.Cross(normal).Normalize()
		for j := 0; j < radial; j++ {
			theta := 2 * math.Pi * float64(j) / float64(radial)
			dir := normal.Mul(math.Cos(theta)).Add(binormal.Mul(math.Sin(theta))).Normalize()
			mesh.Vertices = append(mesh.Vertices, MeshVertex{
				P: s.P.Add(dir.Mul(radius)), N: dir, Heat: s.Heat,
			})
		}
	}
	for i := 0; i+1 < len(rings); i++ {
		for j := 0; j < radial; j++ {
			j1 := (j + 1) % radial
			a := i*radial + j
			b := i*radial + j1
			c := (i+1)*radial + j
			d := (i+1)*radial + j1
			h := (rings[i].Heat + rings[i+1].Heat) * 0.5
			mesh.Triangles = append(mesh.Triangles,
				MeshTriangle{I: a, J: b, K: c, Heat: h},
				MeshTriangle{I: b, J: d, K: c, Heat: h},
			)
		}
	}
	mesh.addCaps(rings[0], rings[len(rings)-1], radial)
	return mesh
}

func (m *TubeMesh) addCaps(first, last PathSample, radial int) {
	startBase := len(m.Vertices)
	for j := 0; j < radial; j++ {
		theta := 2 * math.Pi * float64(j) / float64(radial)
		dir := initialNormal(first.T)
		binormal := first.T.Cross(dir).Normalize()
		p := first.P.Add(dir.Mul(math.Cos(theta)).Add(binormal.Mul(math.Sin(theta))).Mul(m.CableRadius))
		m.Vertices = append(m.Vertices, MeshVertex{P: p, N: first.T.Mul(-1), Heat: first.Heat})
	}
	startCenter := len(m.Vertices)
	m.Vertices = append(m.Vertices, MeshVertex{
		P: first.P, N: first.T.Mul(-1), Heat: first.Heat,
	})
	for j := 0; j < radial; j++ {
		j1 := (j + 1) % radial
		m.Triangles = append(m.Triangles, MeshTriangle{
			I: startCenter, J: startBase + j1, K: startBase + j, Heat: first.Heat,
		})
	}

	endBase := len(m.Vertices)
	normal := initialNormal(last.T)
	binormal := last.T.Cross(normal).Normalize()
	for j := 0; j < radial; j++ {
		theta := 2 * math.Pi * float64(j) / float64(radial)
		dir := normal.Mul(math.Cos(theta)).Add(binormal.Mul(math.Sin(theta))).Normalize()
		p := last.P.Add(dir.Mul(m.CableRadius))
		m.Vertices = append(m.Vertices, MeshVertex{P: p, N: last.T, Heat: last.Heat})
	}
	endCenter := len(m.Vertices)
	m.Vertices = append(m.Vertices, MeshVertex{
		P: last.P, N: last.T, Heat: last.Heat,
	})
	for j := 0; j < radial; j++ {
		j1 := (j + 1) % radial
		m.Triangles = append(m.Triangles, MeshTriangle{
			I: endCenter, J: endBase + j, K: endBase + j1, Heat: last.Heat,
		})
	}
}

func initialNormal(tangent Vec3) Vec3 {
	helper := V(0, 0, 1)
	if math.Abs(tangent.Dot(helper)) > 0.9 {
		helper = V(0, 1, 0)
	}
	return tangent.Cross(helper).Normalize()
}

func transportNormal(normal, prevT, curT Vec3) Vec3 {
	axis := prevT.Cross(curT)
	sinA := axis.Len()
	if sinA < 1e-12 {
		n := normal.Sub(curT.Mul(normal.Dot(curT)))
		if n.Len() < 1e-12 {
			return initialNormal(curT)
		}
		return n.Normalize()
	}
	axis = axis.Mul(1 / sinA)
	cosA := clamp(prevT.Dot(curT), -1, 1)
	// Rodrigues rotation of the previous normal onto the new tangent frame.
	n := normal.Mul(cosA).
		Add(axis.Cross(normal).Mul(sinA)).
		Add(axis.Mul(axis.Dot(normal) * (1 - cosA)))
	n = n.Sub(curT.Mul(n.Dot(curT)))
	if n.Len() < 1e-12 {
		return initialNormal(curT)
	}
	return n.Normalize()
}

func WriteOBJ(w io.Writer, path *CablePath, mesh *TubeMesh) error {
	bw := bufio.NewWriter(w)
	if _, err := fmt.Fprintf(bw, "# %s cable solid\n", "cableroute"); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(bw, "# centreline length %.6f m, radial segments %d\n",
		path.Length, mesh.RadialSegments); err != nil {
		return err
	}
	if _, err := fmt.Fprintln(bw, "o cable_W12-HV"); err != nil {
		return err
	}
	for _, v := range mesh.Vertices {
		if _, err := fmt.Fprintf(bw, "v %.9f %.9f %.9f\n", v.P.X, v.P.Y, v.P.Z); err != nil {
			return err
		}
	}
	for _, v := range mesh.Vertices {
		if _, err := fmt.Fprintf(bw, "vn %.9f %.9f %.9f\n", v.N.X, v.N.Y, v.N.Z); err != nil {
			return err
		}
	}
	for _, t := range mesh.Triangles {
		i, j, k := t.I+1, t.J+1, t.K+1
		if _, err := fmt.Fprintf(bw, "f %d//%d %d//%d %d//%d\n", i, i, j, j, k, k); err != nil {
			return err
		}
	}
	return bw.Flush()
}
