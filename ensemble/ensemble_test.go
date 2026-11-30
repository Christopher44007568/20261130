package ensemble

import (
	"math"
	"testing"
	"time"

	"ensglobe/geo"
)

func TestAlignHandlesMixedCadence(t *testing.T) {
	t0 := time.Unix(0, 0).UTC()
	hour := time.Hour
	members := []Member{
		{ID: 0, Samples: []Sample{
			{Time: t0, Pos: geo.LatLon{Lat: 0, Lon: 0}},
			{Time: t0.Add(2 * hour), Pos: geo.LatLon{Lat: 0, Lon: 20}},
			{Time: t0.Add(4 * hour), Pos: geo.LatLon{Lat: 0, Lon: 40}},
		}},
		{ID: 1, Samples: []Sample{
			{Time: t0.Add(hour), Pos: geo.LatLon{Lat: 1, Lon: 10}},
			{Time: t0.Add(3 * hour), Pos: geo.LatLon{Lat: 1, Lon: 30}},
		}},
	}
	aligned := Align(members, hour)
	if len(aligned.Times) != 5 {
		t.Fatalf("expected 5 aligned frames, got %d", len(aligned.Times))
	}
	if _, ok := aligned.Frames[0].Points[1]; ok {
		t.Fatal("member starting later must not be back-filled")
	}
	v, ok := aligned.Frames[1].Points[0]
	if !ok {
		t.Fatal("first member should cover the one-hour frame")
	}
	want := geo.Slerp(geo.LatLon{Lat: 0, Lon: 0}.Vec(), geo.LatLon{Lat: 0, Lon: 20}.Vec(), 0.5)
	if math.Abs(v.Dot(want)-1) > 1e-9 {
		t.Fatalf("interpolated position %v differs from slerp expectation %v", v, want)
	}
}

func TestAnalyzeProducesConsensusAndRadius(t *testing.T) {
	t0 := time.Unix(0, 0).UTC()
	members := []Member{
		{ID: 0, Samples: []Sample{{Time: t0, Pos: geo.LatLon{Lat: 0, Lon: 0}}, {Time: t0.Add(time.Hour), Pos: geo.LatLon{Lat: 0, Lon: 10}}}},
		{ID: 1, Samples: []Sample{{Time: t0, Pos: geo.LatLon{Lat: 1, Lon: 0}}, {Time: t0.Add(time.Hour), Pos: geo.LatLon{Lat: 1, Lon: 10}}}},
		{ID: 2, Samples: []Sample{{Time: t0, Pos: geo.LatLon{Lat: -1, Lon: 0}}, {Time: t0.Add(time.Hour), Pos: geo.LatLon{Lat: -1, Lon: 10}}}},
	}
	aligned := Align(members, time.Hour)
	stats := Analyze(aligned)
	for i, st := range stats {
		if !st.HasValue {
			t.Fatalf("frame %d has no stats", i)
		}
		if st.Radius <= 0 || st.Radius > geo.Rad(2) {
			t.Fatalf("frame %d radius out of range: %v rad", i, st.Radius)
		}
		if st.Normal.Norm() == 0 {
			t.Fatalf("frame %d missing tangent normal", i)
		}
	}
}

func TestMarkOutliersPreservesExtremeMembers(t *testing.T) {
	members, _ := Generate(DefaultSynth())
	aligned := Align(members, 6*time.Hour)
	stats := Analyze(aligned)
	MarkOutliers(members, aligned, stats)
	var flagged int
	for _, m := range members {
		if m.Outlier {
			flagged++
		}
		if len(members[0].Samples) == 0 {
			t.Fatal("outlier marking must not remove samples")
		}
	}
	if flagged == 0 {
		t.Fatal("synthetic dataset contains deliberate extreme members")
	}
	if flagged == len(members) {
		t.Fatal("robust threshold must not flag the whole ensemble")
	}
}
