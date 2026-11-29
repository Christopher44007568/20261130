package cloud

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"regtool/internal/geom"
)

// Point is one measured scan sample. RGB holds an optional scanner color;
// Confidence and Deviation are filled in by the registration pipeline.
type Point struct {
	Pos        geom.Vec3
	RGB        [3]float64
	Confidence float64
	Deviation  float64 // signed point-to-model distance after registration
}

// PointCloud is a contiguous slice of scan points.
type PointCloud struct {
	Points []*Point
}

// New wraps an existing slice.
func New(pts []*Point) *PointCloud { return &PointCloud{Points: pts} }

// Len implements the basic collection accessor.
func (c *PointCloud) Len() int { return len(c.Points) }

// WriteXYZ writes "x y z r g b" lines (RGB optional, written when non-zero).
func (c *PointCloud) WriteXYZ(w io.Writer) error {
	bw := bufio.NewWriter(w)
	defer bw.Flush()
	for _, p := range c.Points {
		if _, err := fmt.Fprintf(bw, "%.4f %.4f %.4f %.4f %.4f %.4f\n",
			p.Pos.X, p.Pos.Y, p.Pos.Z, p.RGB[0], p.RGB[1], p.RGB[2]); err != nil {
			return err
		}
	}
	return nil
}

// ReadXYZ parses "x y z [r g b]" whitespace-separated lines. Lines
// beginning with '#' are comments and blank lines are skipped.
func ReadXYZ(r io.Reader) (*PointCloud, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 16*1024*1024)
	var pts []*Point
	line := 0
	for sc.Scan() {
		line++
		text := strings.TrimSpace(sc.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		fields := strings.Fields(text)
		if len(fields) < 3 {
			return nil, fmt.Errorf("line %d: need at least 3 columns", line)
		}
		vals := make([]float64, 0, 6)
		for _, f := range fields {
			v, err := strconv.ParseFloat(f, 64)
			if err != nil {
				return nil, fmt.Errorf("line %d: %w", line, err)
			}
			vals = append(vals, v)
		}
		p := &Point{Pos: geom.Vec3{X: vals[0], Y: vals[1], Z: vals[2]}}
		if len(vals) >= 6 {
			p.RGB = [3]float64{vals[3], vals[4], vals[5]}
		}
		pts = append(pts, p)
	}
	return New(pts), sc.Err()
}
