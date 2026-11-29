package sonar

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

// AngleUnit controls CSV angle interpretation. "auto" recognises _rad and
// _deg suffixes in headers; otherwise it defaults to degrees.
type AngleUnit string

const (
	AngleDegrees AngleUnit = "deg"
	AngleRadians AngleUnit = "rad"
	AngleAuto    AngleUnit = "auto"
)

func ParseAngleUnit(s string) (AngleUnit, error) {
	switch AngleUnit(strings.ToLower(strings.TrimSpace(s))) {
	case AngleDegrees:
		return AngleDegrees, nil
	case AngleRadians:
		return AngleRadians, nil
	case AngleAuto, "":
		return AngleAuto, nil
	default:
		return "", fmt.Errorf("angle unit must be deg, rad, or auto")
	}
}

var columnAliases = map[string][]string{
	"range":     {"range", "slant_range", "slantrange", "range_m"},
	"azimuth":   {"azimuth", "azimuth_deg", "azimuth_rad", "beam_angle", "bearing"},
	"elevation": {"elevation", "elevation_deg", "elevation_rad", "tilt", "pitch", "el"},
	"intensity": {"intensity", "echo", "echo_strength", "amplitude", "backscatter", "return_strength", "db"},
	"time":      {"time", "timestamp", "ping_time"},
	"sensor_x":  {"sensor_x", "sonar_x", "pose_x"},
	"sensor_y":  {"sensor_y", "sonar_y", "pose_y"},
	"sensor_z":  {"sensor_z", "sonar_z", "pose_z"},
	"heading":   {"heading", "heading_deg", "heading_rad", "yaw", "yaw_deg", "yaw_rad"},
}

// ReadCSV reads sonar rows. range/azimuth/elevation/intensity are required;
// sensor pose columns are optional and default to the world origin.
func ReadCSV(r io.Reader, unit AngleUnit) ([]Sample, error) {
	br := bufio.NewReaderSize(r, 64*1024)
	comma, err := sniffDelimiter(br)
	if err != nil {
		return nil, err
	}
	cr := csv.NewReader(br)
	cr.Comma = comma
	cr.FieldsPerRecord = 0
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read sonar CSV: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("sonar CSV is empty")
	}
	header := normaliseHeader(rows[0])
	columns, err := mapColumns(header)
	if err != nil {
		return nil, err
	}
	samples := make([]Sample, 0, len(rows)-1)
	for line, row := range rows[1:] {
		if emptyRow(row) {
			continue
		}
		sample, ok, err := parseRow(row, columns, header, unit)
		if err != nil {
			return nil, fmt.Errorf("CSV line %d: %w", line+2, err)
		}
		if ok {
			samples = append(samples, sample)
		}
	}
	if len(samples) == 0 {
		return nil, fmt.Errorf("sonar CSV contains no valid samples")
	}
	return samples, nil
}

func sniffDelimiter(br *bufio.Reader) (rune, error) {
	data, err := br.Peek(8192)
	if err != nil && err != io.EOF && err != bufio.ErrBufferFull {
		return 0, fmt.Errorf("inspect sonar CSV: %w", err)
	}
	line := string(data)
	if i := strings.IndexByte(line, '\n'); i >= 0 {
		line = line[:i]
	}
	best, count := ',', strings.Count(line, ",")
	for _, candidate := range []rune{';', '\t'} {
		if n := strings.Count(line, string(candidate)); n > count {
			best, count = candidate, n
		}
	}
	if count == 0 {
		return 0, fmt.Errorf("CSV header needs a comma, semicolon, or tab delimiter")
	}
	return best, nil
}

func normaliseHeader(row []string) []string {
	out := make([]string, len(row))
	for i, value := range row {
		value = strings.TrimPrefix(value, "\ufeff")
		value = strings.ToLower(strings.TrimSpace(value))
		value = strings.ReplaceAll(value, " ", "_")
		out[i] = value
	}
	return out
}

func mapColumns(header []string) (map[string]int, error) {
	columns := make(map[string]int, len(columnAliases))
	for field, aliases := range columnAliases {
		for _, alias := range aliases {
			for i, name := range header {
				if name == alias {
					columns[field] = i
					break
				}
			}
			if _, ok := columns[field]; ok {
				break
			}
		}
	}
	for _, required := range []string{"range", "azimuth", "elevation", "intensity"} {
		if _, ok := columns[required]; !ok {
			return nil, fmt.Errorf("sonar CSV missing required column %q", required)
		}
	}
	return columns, nil
}

func parseRow(row []string, columns map[string]int, header []string, unit AngleUnit) (Sample, bool, error) {
	value := func(field string) (float64, error) {
		i, ok := columns[field]
		if !ok {
			return 0, nil
		}
		if i >= len(row) || strings.TrimSpace(row[i]) == "" {
			return math.NaN(), nil
		}
		return strconv.ParseFloat(strings.TrimSpace(row[i]), 64)
	}
	var sample Sample
	fields := []struct {
		name string
		dst  *float64
	}{
		{"range", &sample.Range},
		{"azimuth", &sample.Azimuth},
		{"elevation", &sample.Elevation},
		{"intensity", &sample.Intensity},
		{"time", &sample.Time},
		{"sensor_x", &sample.Pose.X},
		{"sensor_y", &sample.Pose.Y},
		{"sensor_z", &sample.Pose.Z},
		{"heading", &sample.Pose.Heading},
	}
	for _, field := range fields {
		v, err := value(field.name)
		if err != nil {
			return Sample{}, false, fmt.Errorf("column %s: %w", field.name, err)
		}
		if math.IsNaN(v) {
			if field.name == "range" || field.name == "azimuth" ||
				field.name == "elevation" || field.name == "intensity" {
				return Sample{}, false, nil
			}
			continue
		}
		*field.dst = v
	}
	azimuthFactor := columnAngleFactor(columns, header, "azimuth", unit)
	elevationFactor := columnAngleFactor(columns, header, "elevation", unit)
	headingFactor := columnAngleFactor(columns, header, "heading", unit)
	sample.Azimuth *= azimuthFactor
	sample.Elevation *= elevationFactor
	sample.Pose.Heading *= headingFactor
	if !finite(sample.Range) || sample.Range <= 0 {
		return Sample{}, false, nil
	}
	return sample, true, nil
}

func columnAngleFactor(columns map[string]int, header []string, field string, unit AngleUnit) float64 {
	if unit == AngleRadians {
		return 1
	}
	if unit == AngleDegrees {
		return math.Pi / 180
	}
	i, ok := columns[field]
	if ok && i < len(header) && strings.HasSuffix(header[i], "_rad") {
		return 1
	}
	return math.Pi / 180
}

func emptyRow(row []string) bool {
	for _, field := range row {
		if strings.TrimSpace(field) != "" {
			return false
		}
	}
	return true
}
