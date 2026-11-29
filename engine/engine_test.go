package engine

import (
	"strings"
	"testing"

	"siteanim/schedule"
)

func loadTestSchedule(t *testing.T) *schedule.Schedule {
	t.Helper()
	s, err := schedule.ReadAndValidate(
		strings.NewReader(testCSV), schedule.ParseCSV)
	if err != nil {
		t.Fatalf("load schedule: %v", err)
	}
	return s
}

const testCSV = `id,type,floor,batch,phase,sequence,x,y,z,dx,dy,dz
FT-0,FOOTING,F0,B0,FOUNDATION,1,0,0,0,1,1,1
FT-1,FOOTING,F0,B0,FOUNDATION,2,4,0,0,1,1,1
CB-0,COLUMN,F1,B1,SUBSTRUCTURE,3,0,0,1,1,1,3
CB-1,COLUMN,F1,B1,SUBSTRUCTURE,4,4,0,1,1,1,3
BM-0,BEAM,F1,B2,SUPERSTRUCTURE,5,0,0,3.5,4,1,0.5
RF-0,SLAB,F2,B3,TOPPING,6,0,0,6.5,4,4,0.3
`

func TestAppearanceFollowsSchedule(t *testing.T) {
	e, err := New(loadTestSchedule(t), schedule.Filters{})
	if err != nil {
		t.Fatal(err)
	}
	var seen []string
	for {
		f, ok := e.Next()
		if !ok {
			break
		}
		last := f.Visible[len(f.Visible)-1]
		seen = append(seen, last.ID)
	}
	want := []string{"FT-0", "FT-1", "CB-0", "CB-1", "BM-0", "RF-0"}
	if strings.Join(seen, ",") != strings.Join(want, ",") {
		t.Fatalf("appearance order = %v, want %v", seen, want)
	}
}

func TestInstalledComponentsNeverDisappear(t *testing.T) {
	e, _ := New(loadTestSchedule(t), schedule.Filters{})
	frames := e.ReplayAll()
	if len(frames) != 7 {
		t.Fatalf("got %d frames, want 7 (0..6)", len(frames))
	}
	for i := 1; i < len(frames); i++ {
		prev := idSet(frames[i-1].Visible)
		for id := range prev {
			if !idSet(frames[i].Visible)[id] {
				t.Fatalf("frame %d lost component %s installed earlier", i, id)
			}
		}
		if len(frames[i].Visible) != i {
			t.Fatalf("frame %d shows %d components, want %d",
				i, len(frames[i].Visible), i)
		}
	}
}

func TestUninstalledComponentsCastNoShadows(t *testing.T) {
	e, _ := New(loadTestSchedule(t), schedule.Filters{})
	for step := 0; step <= e.TotalSteps(); step++ {
		f, err := e.JumpTo(step)
		if err != nil {
			t.Fatal(err)
		}
		if len(f.ShadowCasters) != step {
			t.Fatalf("step %d: %d shadow casters, want %d",
				step, len(f.ShadowCasters), step)
		}
		for _, c := range f.ShadowCasters {
			if !e.IsInstalled(c.ID) {
				t.Fatalf("uninstalled %s casts a shadow", c.ID)
			}
		}
	}
}

func TestFiltersDoNotAdvanceInstallation(t *testing.T) {
	s := loadTestSchedule(t)
	e, err := New(s, schedule.Filters{Floors: []string{"F1"}})
	if err != nil {
		t.Fatal(err)
	}
	f, _ := e.JumpTo(4)
	if f.Installed != 4 {
		t.Fatalf("installed = %d, want 4", f.Installed)
	}
	if len(f.Visible) != 2 {
		t.Fatalf("visible = %d, want only the two F1 columns", len(f.Visible))
	}
	for _, c := range f.Visible {
		if c.Floor != "F1" {
			t.Fatalf("filter leaked component from floor %s", c.Floor)
		}
	}
}

func TestFilterByTypeAndBatch(t *testing.T) {
	s := loadTestSchedule(t)
	e, err := New(s, schedule.Filters{
		Types:   []string{"BEAM"},
		Batches: []string{"B2"},
	})
	if err != nil {
		t.Fatal(err)
	}
	f, _ := e.JumpTo(e.TotalSteps())
	if len(f.Visible) != 1 || f.Visible[0].ID != "BM-0" {
		t.Fatalf("visible = %v, want only BM-0", f.Visible)
	}
}

func TestFilteredPlaybackStillMonotonic(t *testing.T) {
	s := loadTestSchedule(t)
	e, err := New(s, schedule.Filters{Floors: []string{"F1", "F2"}})
	if err != nil {
		t.Fatal(err)
	}
	frames := e.ReplayAll()
	for i := 1; i < len(frames); i++ {
		prev := idSet(frames[i-1].Visible)
		for id := range prev {
			if !idSet(frames[i].Visible)[id] {
				t.Fatalf("filtered frame %d lost previously visible %s", i, id)
			}
		}
	}
}

func TestUnknownFilterRejected(t *testing.T) {
	s := loadTestSchedule(t)
	if _, err := New(s, schedule.Filters{Floors: []string{"F9"}}); err == nil {
		t.Fatal("expected error for unknown floor filter")
	}
}

func TestPhaseEndFrames(t *testing.T) {
	e, _ := New(loadTestSchedule(t), schedule.Filters{})
	frames := e.PhaseEndFrames()
	if len(frames) != 4 {
		t.Fatalf("got %d phase frames, want 4", len(frames))
	}
	// Each phase in the tiny fixture contains different component counts.
	wantInstalled := []int{2, 4, 5, 6}
	for i, f := range frames {
		if f.Installed != wantInstalled[i] {
			t.Fatalf("phase %d installed = %d, want %d",
				i, f.Installed, wantInstalled[i])
		}
	}
}

func idSet(cs []schedule.Component) map[string]bool {
	m := make(map[string]bool, len(cs))
	for _, c := range cs {
		m[c.ID] = true
	}
	return m
}
