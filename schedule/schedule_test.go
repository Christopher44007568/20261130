package schedule

import (
	"strings"
	"testing"
)

const validCSV = `id,type,floor,batch,phase,sequence,x,y,z,dx,dy,dz
FT-0,FOOTING,F0,B0,FOUNDATION,1,0,0,0,1,1,1
CB-0,COLUMN,F1,B1,SUBSTRUCTURE,2,0,0,1,1,1,3
BM-0,BEAM,F1,B2,SUPERSTRUCTURE,3,0,0,3.5,4,1,0.5
RF-0,SLAB,F2,B3,TOPPING,4,0,0,6.5,4,4,0.3
`

func TestParseAndValidate(t *testing.T) {
	s, err := ReadAndValidate(strings.NewReader(validCSV), ParseCSV)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Components) != 4 {
		t.Fatalf("got %d components", len(s.Components))
	}
	if s.Components[0].ID != "FT-0" || s.Components[3].ID != "RF-0" {
		t.Fatalf("components not sorted by sequence: %v", s.Components)
	}
}

func TestRejectsOutOfOrderPhases(t *testing.T) {
	bad := strings.Replace(validCSV,
		"RF-0,SLAB,F2,B3,TOPPING,4",
		"RF-0,SLAB,F2,B3,FOUNDATION,4", 1)
	_, err := ReadAndValidate(strings.NewReader(bad), ParseCSV)
	if err == nil {
		t.Fatal("expected phase-order validation error")
	}
}

func TestRejectsNonContiguousSequence(t *testing.T) {
	bad := strings.Replace(validCSV, ",3,", ",5,", 1)
	_, err := ReadAndValidate(strings.NewReader(bad), ParseCSV)
	if err == nil {
		t.Fatal("expected non-contiguous sequence error")
	}
}

func TestRejectsDuplicateID(t *testing.T) {
	bad := strings.Replace(validCSV, "RF-0,", "CB-0,", 1)
	_, err := ReadAndValidate(strings.NewReader(bad), ParseCSV)
	if err == nil {
		t.Fatal("expected duplicate ID error")
	}
}

func TestFilters(t *testing.T) {
	s, _ := ReadAndValidate(strings.NewReader(validCSV), ParseCSV)
	f := Filters{Types: []string{"COLUMN"}, Floors: []string{"F1"}}
	if !f.Matches(s.Components[1]) {
		t.Fatal("column should match")
	}
	if f.Matches(s.Components[0]) {
		t.Fatal("footing should not match type filter")
	}
	empty := Filters{}
	for _, c := range s.Components {
		if !empty.Matches(c) {
			t.Fatal("empty filters must match everything")
		}
	}
}

func TestPhaseEndSequence(t *testing.T) {
	s, _ := ReadAndValidate(strings.NewReader(validCSV), ParseCSV)
	ends := s.PhaseEndSequence()
	if ends[PhaseFoundation] != 1 || ends[PhaseTopping] != 4 {
		t.Fatalf("unexpected phase ends: %v", ends)
	}
}
