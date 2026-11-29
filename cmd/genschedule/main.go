// Command genschedule emits the default construction progress table as CSV.
//
// The model is a 4x3 column grid with three floors above a foundation:
//   - FOUNDATION:    12 footings + 17 ground beams
//   - SUBSTRUCTURE:  floor F1 columns, beams and slabs
//   - SUPERSTRUCTURE: floor F2 columns, beams and slabs
//   - TOPPING:       floor F3 (roof) columns, beams and slabs
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"

	"siteanim/schedule"
)

const (
	nx = 4 // nodes along X
	ny = 3 // nodes along Y
	sx = 4.0
	sy = 4.0
	h  = 3.0
)

type row struct {
	id, typ, floor, batch string
	phase                 schedule.Phase
	x, y, z, dx, dy, dz   float64
}

func main() {
	out := flag.String("o", "", "output file (default stdout)")
	flag.Parse()

	var rows []row
	seq := 0
	add := func(r row) {
		seq++
		_ = seq
		rows = append(rows, r)
	}

	// Foundation footings, row-major over the column grid.
	for j := 0; j < ny; j++ {
		for i := 0; i < nx; i++ {
			add(row{
				id: fmt.Sprintf("FT-%d-%d", i, j), typ: "FOOTING",
				floor: "F0", batch: "F0-01", phase: schedule.PhaseFoundation,
				x: float64(i)*sx - 0.7, y: float64(j)*sy - 0.7, z: 0,
				dx: 1.4, dy: 1.4, dz: 0.5,
			})
		}
	}
	// Foundation beams: east-west first, then north-south.
	for j := 0; j < ny; j++ {
		for i := 0; i < nx-1; i++ {
			add(row{
				id: fmt.Sprintf("FBX-%d-%d", i, j), typ: "BEAM",
				floor: "F0", batch: "F0-02", phase: schedule.PhaseFoundation,
				x: float64(i) * sx, y: float64(j)*sy - 0.25, z: 0.5,
				dx: sx, dy: 0.5, dz: 0.5,
			})
		}
	}
	for i := 0; i < nx; i++ {
		for j := 0; j < ny-1; j++ {
			add(row{
				id: fmt.Sprintf("FBY-%d-%d", i, j), typ: "BEAM",
				floor: "F0", batch: "F0-02", phase: schedule.PhaseFoundation,
				x: float64(i)*sx - 0.25, y: float64(j) * sy, z: 0.5,
				dx: 0.5, dy: sy, dz: 0.5,
			})
		}
	}

	floors := []struct {
		name  string
		phase schedule.Phase
	}{
		{"F1", schedule.PhaseSubstructure},
		{"F2", schedule.PhaseSuperstructure},
		{"F3", schedule.PhaseTopping},
	}
	for k, fl := range floors {
		base := 1.0 + float64(k)*h
		// Columns.
		for j := 0; j < ny; j++ {
			for i := 0; i < nx; i++ {
				add(row{
					id: fmt.Sprintf("C%s-%d-%d", fl.name, i, j), typ: "COLUMN",
					floor: fl.name, batch: fl.name + "-01", phase: fl.phase,
					x: float64(i)*sx - 0.25, y: float64(j)*sy - 0.25, z: base,
					dx: 0.5, dy: 0.5, dz: h,
				})
			}
		}
		// East-west beams.
		for j := 0; j < ny; j++ {
			for i := 0; i < nx-1; i++ {
				add(row{
					id: fmt.Sprintf("BX%s-%d-%d", fl.name, i, j), typ: "BEAM",
					floor: fl.name, batch: fl.name + "-02", phase: fl.phase,
					x: float64(i) * sx, y: float64(j)*sy - 0.25, z: base + h - 0.5,
					dx: sx, dy: 0.5, dz: 0.5,
				})
			}
		}
		// North-south beams.
		for i := 0; i < nx; i++ {
			for j := 0; j < ny-1; j++ {
				add(row{
					id: fmt.Sprintf("BY%s-%d-%d", fl.name, i, j), typ: "BEAM",
					floor: fl.name, batch: fl.name + "-02", phase: fl.phase,
					x: float64(i)*sx - 0.25, y: float64(j) * sy, z: base + h - 0.5,
					dx: 0.5, dy: sy, dz: 0.5,
				})
			}
		}
		// Slabs, one per grid cell.
		for j := 0; j < ny-1; j++ {
			for i := 0; i < nx-1; i++ {
				add(row{
					id: fmt.Sprintf("SL%s-%d-%d", fl.name, i, j), typ: "SLAB",
					floor: fl.name, batch: fl.name + "-03", phase: fl.phase,
					x: float64(i) * sx, y: float64(j) * sy, z: base + h - 0.3,
					dx: sx, dy: sy, dz: 0.3,
				})
			}
		}
	}

	w := os.Stdout
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"id", "type", "floor", "batch", "phase", "sequence",
		"x", "y", "z", "dx", "dy", "dz",
	})
	for i, r := range rows {
		rec := []string{
			r.id, r.typ, r.floor, r.batch, string(r.phase),
			fmt.Sprint(i + 1),
			fmt.Sprint(r.x), fmt.Sprint(r.y), fmt.Sprint(r.z),
			fmt.Sprint(r.dx), fmt.Sprint(r.dy), fmt.Sprint(r.dz),
		}
		if err := cw.Write(rec); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
	cw.Flush()
	if err := cw.Error(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
