package main

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Element describes covalent radius (Angstrom), CPK color and metallicity.
type Element struct {
	Symbol string
	Rcov   float64
	Rvdw   float64
	Color  Color
	Metal  bool
}

var elements = map[string]Element{
	"H":  {"H", 0.31, 1.20, RGB(0.92, 0.92, 0.92), false},
	"C":  {"C", 0.76, 1.70, RGB(0.25, 0.25, 0.28), false},
	"N":  {"N", 0.71, 1.55, RGB(0.19, 0.32, 0.85), false},
	"O":  {"O", 0.66, 1.52, RGB(0.85, 0.20, 0.20), false},
	"F":  {"F", 0.57, 1.47, RGB(0.55, 0.85, 0.55), false},
	"P":  {"P", 1.07, 1.80, RGB(0.95, 0.55, 0.10), false},
	"S":  {"S", 1.05, 1.80, RGB(0.90, 0.85, 0.20), false},
	"Cl": {"Cl", 1.02, 1.75, RGB(0.30, 0.80, 0.30), false},
	"Fe": {"Fe", 1.24, 2.00, RGB(0.85, 0.50, 0.20), true},
	"Pt": {"Pt", 1.36, 2.10, RGB(0.75, 0.78, 0.82), true},
	"Cu": {"Cu", 1.32, 2.00, RGB(0.80, 0.50, 0.30), true},
	"Zn": {"Zn", 1.22, 2.10, RGB(0.55, 0.60, 0.70), true},
}

func lookupElement(sym string) Element {
	if e, ok := elements[sym]; ok {
		return e
	}
	return Element{sym, 0.77, 1.7, RGB(0.8, 0.4, 0.8), false}
}

// Bond order encoding: 0 = coordination, 1/2/3 = covalent order,
// 1.5 = aromatic (solid + dashed inner stick).
type Bond struct {
	I, J  int
	Order float64
	Coord bool
}

type Atom struct {
	Elem  Element
	Pos   Vec3
	Alpha float64 // 1 = opaque; <1 renders transparent (sorted at draw time)
}

type Molecule struct {
	Atoms []Atom
	Bonds []Bond
	Site  int // active-site atom index, -1 when unset
}

// ParseMolecule reads an extended XYZ stream:
//
//	<n>
//	<comment>
//	Sym x y z [alpha]      (n lines)
//	BOND i j order         (optional, 1-based)
//	COORD i j              (optional coordination bond)
//	SITE i                 (optional active-site atom)
func ParseMolecule(r io.Reader) (*Molecule, error) {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	var lines []string
	for sc.Scan() {
		lines = append(lines, strings.TrimSpace(sc.Text()))
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	if len(lines) < 2 {
		return nil, fmt.Errorf("file too short for XYZ format")
	}
	n, err := strconv.Atoi(strings.Fields(lines[0])[0])
	if err != nil {
		return nil, fmt.Errorf("bad atom count: %w", err)
	}
	if len(lines) < 2+n {
		return nil, fmt.Errorf("expected %d atom lines, got %d", n, len(lines)-2)
	}
	m := &Molecule{Site: -1}
	for k := 0; k < n; k++ {
		f := strings.Fields(lines[2+k])
		if len(f) < 4 {
			return nil, fmt.Errorf("atom line %d: need symbol x y z", k+1)
		}
		x, _ := strconv.ParseFloat(f[1], 64)
		y, _ := strconv.ParseFloat(f[2], 64)
		z, _ := strconv.ParseFloat(f[3], 64)
		alpha := 1.0
		if len(f) >= 5 {
			if a, err := strconv.ParseFloat(f[4], 64); err == nil {
				alpha = clamp01(a)
			}
		}
		m.Atoms = append(m.Atoms, Atom{lookupElement(f[0]), V(x, y, z), alpha})
	}
	for _, ln := range lines[2+n:] {
		f := strings.Fields(ln)
		if len(f) == 0 {
			continue
		}
		switch strings.ToUpper(f[0]) {
		case "BOND":
			if len(f) < 4 {
				return nil, fmt.Errorf("BOND needs: i j order")
			}
			i, _ := strconv.Atoi(f[1])
			j, _ := strconv.Atoi(f[2])
			o, _ := strconv.ParseFloat(f[3], 64)
			m.Bonds = append(m.Bonds, Bond{i - 1, j - 1, o, o == 0})
		case "COORD":
			if len(f) < 3 {
				return nil, fmt.Errorf("COORD needs: i j")
			}
			i, _ := strconv.Atoi(f[1])
			j, _ := strconv.Atoi(f[2])
			m.Bonds = append(m.Bonds, Bond{i - 1, j - 1, 0, true})
		case "SITE":
			if len(f) < 2 {
				return nil, fmt.Errorf("SITE needs: i")
			}
			i, _ := strconv.Atoi(f[1])
			m.Site = i - 1
		}
	}
	if len(m.Bonds) == 0 {
		m.perceiveBonds()
	}
	if m.Site < 0 {
		m.Site = m.guessSite()
	}
	return m, nil
}

// perceiveBonds derives connectivity from interatomic distances.
// Metal-ligand contacts become coordination bonds; covalent bonds get
// an order estimated from the distance vs. the single-bond reference.
func (m *Molecule) perceiveBonds() {
	for i := 0; i < len(m.Atoms); i++ {
		for j := i + 1; j < len(m.Atoms); j++ {
			a, b := m.Atoms[i], m.Atoms[j]
			d := a.Pos.Dist(b.Pos)
			if a.Elem.Metal || b.Elem.Metal {
				// Coordination: metal to donor atom within typical
				// metal-ligand distance (1.7-2.8 A window).
				if d > 1.5 && d < 2.9 && !(a.Elem.Metal && b.Elem.Metal) {
					m.Bonds = append(m.Bonds, Bond{i, j, 0, true})
				}
				continue
			}
			ref := a.Elem.Rcov + b.Elem.Rcov
			if d > ref*1.25+0.15 || d < 0.4 {
				continue
			}
			order := 1.0
			switch ratio := d / ref; {
			case ratio < 0.87:
				order = 3
			case ratio < 0.97:
				order = 2
			}
			m.Bonds = append(m.Bonds, Bond{i, j, order, false})
		}
	}
}

// guessSite picks the first metal atom, else the most-connected atom.
func (m *Molecule) guessSite() int {
	for i, a := range m.Atoms {
		if a.Elem.Metal {
			return i
		}
	}
	deg := make([]int, len(m.Atoms))
	for _, b := range m.Bonds {
		deg[b.I]++
		deg[b.J]++
	}
	best, bestDeg := 0, -1
	for i, d := range deg {
		if d > bestDeg {
			best, bestDeg = i, d
		}
	}
	return best
}

// Center returns the geometric center of the molecule.
func (m *Molecule) Center() Vec3 {
	c := Vec3{}
	for _, a := range m.Atoms {
		c = c.Add(a.Pos)
	}
	if len(m.Atoms) > 0 {
		c = c.Scale(1 / float64(len(m.Atoms)))
	}
	return c
}

// Radius returns the bounding radius around c.
func (m *Molecule) Radius(c Vec3) float64 {
	r := 0.0
	for _, a := range m.Atoms {
		if d := a.Pos.Dist(c) + a.Elem.Rvdw*0.5; d > r {
			r = d
		}
	}
	return r
}
