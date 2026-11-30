package main

import (
	"bufio"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"strconv"
	"strings"
)

// SavePoints writes points in the XYZIC text format:
// "x y z intensity class" per line, intensity normalized to [0,1].
func SavePoints(path string, points []Point) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	if _, err := fmt.Fprintln(w, "# lidarviz XYZIC: x y z intensity[0..1] class"); err != nil {
		return err
	}
	for _, p := range points {
		if _, err := fmt.Fprintf(w, "%.4f %.4f %.4f %.4f %d\n",
			p.X, p.Y, p.Z, p.Intensity, p.Class); err != nil {
			return err
		}
	}
	return w.Flush()
}

// LoadPoints reads XYZIC files. Blank lines and lines starting with '#' are
// skipped. If any intensity exceeds 1 the whole channel is assumed to hold
// raw values and is rescaled against the file maximum.
func LoadPoints(path string) ([]Point, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var points []Point
	rawMax := 0.0
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 5 {
			return nil, fmt.Errorf("%s:%d: expected 5 fields, got %d", path, lineNo, len(fields))
		}
		p, err := parsePoint(fields)
		if err != nil {
			return nil, fmt.Errorf("%s:%d: %w", path, lineNo, err)
		}
		if p.Intensity > rawMax {
			rawMax = p.Intensity
		}
		points = append(points, p)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(points) == 0 {
		return nil, fmt.Errorf("%s: no points", path)
	}
	if rawMax > 1.0 {
		rescaleIntensity(points, rawMax)
	}
	return points, nil
}

func parsePoint(fields []string) (Point, error) {
	var nums [5]float64
	for i, field := range fields[:5] {
		v, err := strconv.ParseFloat(field, 64)
		if err != nil {
			return Point{}, fmt.Errorf("field %d: %w", i+1, err)
		}
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Point{}, fmt.Errorf("field %d: non-finite value", i+1)
		}
		nums[i] = v
	}
	return Point{
		X:         nums[0],
		Y:         nums[1],
		Z:         nums[2],
		Intensity: nums[3],
		Class:     Class(uint16(nums[4])),
	}, nil
}

func rescaleIntensity(points []Point, max float64) {
	for i := range points {
		points[i].Intensity = clamp01(points[i].Intensity / max)
	}
}

// SavePNG encodes an RGBA image as a PNG file.
func SavePNG(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return enc.Encode(f, img)
}
