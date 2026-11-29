package main

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

type Vec3 struct {
	X float64 `json:"X"`
	Y float64 `json:"Y"`
	Z float64 `json:"Z"`
}

func (v Vec3) Add(o Vec3) Vec3    { return Vec3{v.X + o.X, v.Y + o.Y, v.Z + o.Z} }
func (v Vec3) Sub(o Vec3) Vec3    { return Vec3{v.X - o.X, v.Y - o.Y, v.Z - o.Z} }
func (v Vec3) Mul(s float64) Vec3 { return Vec3{v.X * s, v.Y * s, v.Z * s} }
func (v Vec3) Dot(o Vec3) float64 { return v.X*o.X + v.Y*o.Y + v.Z*o.Z }
func (v Vec3) Cross(o Vec3) Vec3 {
	return Vec3{v.Y*o.Z - v.Z*o.Y, v.Z*o.X - v.X*o.Z, v.X*o.Y - v.Y*o.X}
}
func (v Vec3) Length() float64 { return math.Sqrt(v.Dot(v)) }
func (v Vec3) Normalized() Vec3 {
	l := v.Length()
	if l < 1e-15 {
		return Vec3{}
	}
	return v.Mul(1 / l)
}
func (v Vec3) Distance(o Vec3) float64 { return v.Sub(o).Length() }

type Face struct {
	V     [3]int
	Group string
}

type Mesh struct {
	Vertices []Vec3
	Faces    []Face
}

type Bounds struct {
	Min Vec3 `json:"Min"`
	Max Vec3 `json:"Max"`
}

func (b Bounds) Extent() Vec3      { return b.Max.Sub(b.Min) }
func (b Bounds) Diagonal() float64 { return b.Extent().Length() }

func (m *Mesh) Bounds() Bounds {
	if len(m.Vertices) == 0 {
		return Bounds{}
	}
	b := Bounds{Min: m.Vertices[0], Max: m.Vertices[0]}
	for _, v := range m.Vertices[1:] {
		b.Min.X = math.Min(b.Min.X, v.X)
		b.Min.Y = math.Min(b.Min.Y, v.Y)
		b.Min.Z = math.Min(b.Min.Z, v.Z)
		b.Max.X = math.Max(b.Max.X, v.X)
		b.Max.Y = math.Max(b.Max.Y, v.Y)
		b.Max.Z = math.Max(b.Max.Z, v.Z)
	}
	return b
}

func (m *Mesh) VertexHash() string {
	h := sha256.New()
	for _, v := range m.Vertices {
		fmt.Fprintf(h, "%.17g,%.17g,%.17g\n", v.X, v.Y, v.Z)
	}
	return hex.EncodeToString(h.Sum(nil))
}

func (m *Mesh) SurfaceArea(faces []Face) float64 {
	var area float64
	for _, f := range faces {
		area += triangleArea(m.Vertices[f.V[0]], m.Vertices[f.V[1]], m.Vertices[f.V[2]])
	}
	return area
}

func (m *Mesh) MedianEdgeLength() float64 {
	lengths := make([]float64, 0, len(m.Faces)*2)
	for _, f := range m.Faces {
		a, b, c := m.Vertices[f.V[0]], m.Vertices[f.V[1]], m.Vertices[f.V[2]]
		lengths = append(lengths, a.Distance(b), b.Distance(c), c.Distance(a))
	}
	if len(lengths) == 0 {
		return 0
	}
	sortFloat64(lengths)
	return lengths[len(lengths)/2]
}

func triangleArea(a, b, c Vec3) float64 {
	return b.Sub(a).Cross(c.Sub(a)).Length() * 0.5
}

func faceNormal(a, b, c Vec3) Vec3 {
	return b.Sub(a).Cross(c.Sub(a)).Normalized()
}

func sortFloat64(v []float64) {
	for i := 1; i < len(v); i++ {
		x := v[i]
		j := i - 1
		for j >= 0 && v[j] > x {
			v[j+1] = v[j]
			j--
		}
		v[j+1] = x
	}
}

func LoadOBJ(path string) (*Mesh, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	m := &Mesh{}
	group := "original_scan"
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 2*1024*1024)
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Fields(text)
		switch fields[0] {
		case "v":
			if len(fields) < 4 {
				return nil, fmt.Errorf("line %d: invalid vertex", line)
			}
			var p [3]float64
			for i := range p {
				p[i], err = strconv.ParseFloat(fields[i+1], 64)
				if err != nil {
					return nil, fmt.Errorf("line %d: invalid vertex coordinate: %w", line, err)
				}
			}
			m.Vertices = append(m.Vertices, Vec3{p[0], p[1], p[2]})
		case "g", "o":
			if len(fields) > 1 {
				group = strings.Join(fields[1:], "_")
			}
		case "f":
			if len(fields) < 4 {
				continue
			}
			idx := make([]int, 0, len(fields)-1)
			for _, token := range fields[1:] {
				part := strings.SplitN(token, "/", 2)[0]
				n, parseErr := strconv.Atoi(part)
				if parseErr != nil {
					return nil, fmt.Errorf("line %d: invalid face index %q", line, token)
				}
				if n < 0 {
					n = len(m.Vertices) + n + 1
				}
				if n < 1 || n > len(m.Vertices) {
					return nil, fmt.Errorf("line %d: face index %d out of range", line, n)
				}
				idx = append(idx, n-1)
			}
			for i := 1; i+1 < len(idx); i++ {
				m.Faces = append(m.Faces, Face{V: [3]int{idx[0], idx[i], idx[i+1]}, Group: group})
			}
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(m.Vertices) == 0 || len(m.Faces) == 0 {
		return nil, fmt.Errorf("OBJ contains no usable mesh")
	}
	return m, nil
}

func WriteOBJ(path string, vertices []Vec3, faces []Face) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriterSize(f, 64*1024)
	fmt.Fprintln(w, "# sculptrepair: original vertices are never moved")
	for _, v := range vertices {
		fmt.Fprintf(w, "v %s %s %s\n",
			strconv.FormatFloat(v.X, 'g', -1, 64),
			strconv.FormatFloat(v.Y, 'g', -1, 64),
			strconv.FormatFloat(v.Z, 'g', -1, 64))
	}
	last := ""
	for _, face := range faces {
		if face.Group != last {
			fmt.Fprintf(w, "g %s\n", face.Group)
			last = face.Group
		}
		fmt.Fprintf(w, "f %d %d %d\n", face.V[0]+1, face.V[1]+1, face.V[2]+1)
	}
	return w.Flush()
}
