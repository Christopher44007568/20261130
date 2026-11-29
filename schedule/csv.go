package schedule

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// CSV columns, in fixed order.
var csvHeader = []string{
	"id", "type", "floor", "batch", "phase", "sequence",
	"x", "y", "z", "dx", "dy", "dz",
}

// ParseCSV reads a progress table from CSV.
//
// The first row must be the header from csvHeader. Rows are sorted by
// sequence before being returned, so input order never matters.
func ParseCSV(r io.Reader) (*Schedule, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = len(csvHeader)
	cr.TrimLeadingSpace = true

	header, err := cr.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	for i, want := range csvHeader {
		if strings.TrimSpace(header[i]) != want {
			return nil, fmt.Errorf("header column %d is %q, want %q", i, header[i], want)
		}
	}

	var comps []Component
	line := 1
	for {
		row, err := cr.Read()
		if err == io.EOF {
			break
		}
		line++
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		c, err := parseRow(row)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", line, err)
		}
		comps = append(comps, c)
	}

	sortBySequence(comps)
	return &Schedule{Components: comps}, nil
}

func parseRow(row []string) (Component, error) {
	seq, err := strconv.Atoi(strings.TrimSpace(row[5]))
	if err != nil {
		return Component{}, fmt.Errorf("bad sequence %q: %w", row[5], err)
	}
	nums := make([]float64, 6)
	for i := 0; i < 6; i++ {
		nums[i], err = strconv.ParseFloat(strings.TrimSpace(row[6+i]), 64)
		if err != nil {
			return Component{}, fmt.Errorf("bad geometry field %q: %w", row[6+i], err)
		}
	}
	return Component{
		ID:       strings.TrimSpace(row[0]),
		Type:     strings.TrimSpace(row[1]),
		Floor:    strings.TrimSpace(row[2]),
		Batch:    strings.TrimSpace(row[3]),
		Phase:    Phase(strings.TrimSpace(row[4])),
		Sequence: seq,
		X:        nums[0],
		Y:        nums[1],
		Z:        nums[2],
		DX:       nums[3],
		DY:       nums[4],
		DZ:       nums[5],
	}, nil
}

func sortBySequence(comps []Component) {
	// Insertion sort keeps the implementation dependency-free and is fast
	// for the table sizes used here.
	for i := 1; i < len(comps); i++ {
		c := comps[i]
		j := i - 1
		for j >= 0 && comps[j].Sequence > c.Sequence {
			comps[j+1] = comps[j]
			j--
		}
		comps[j+1] = c
	}
}
