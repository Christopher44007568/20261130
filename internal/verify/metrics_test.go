package verify

import (
	"testing"

	"terrainrelief/internal/satellite"
	"terrainrelief/internal/terrain"
)

func TestScaleCorrectionAndCoastAudit(t *testing.T) {
	ter := terrain.New()
	tex := satellite.Generate()
	m := Analyze(ter, tex)

	if m.CoastLeakPixels != 0 {
		t.Fatalf("satellite image leaks %d opaque pixels beyond the coast", m.CoastLeakPixels)
	}
	if m.SatelliteOpaquePixels == 0 {
		t.Fatal("satellite image is empty")
	}
	if m.Scale.CorrectedMaxDeviation > 0.15 {
		t.Fatalf("corrected scale deviation too large: %f", m.Scale.CorrectedMaxDeviation)
	}
	if m.Scale.FlatPlaneMaxDeviation < 1 {
		t.Fatalf("flat-plane comparison should expose strong stretching, got %f", m.Scale.FlatPlaneMaxDeviation)
	}
	if m.Scale.CorrectedMaxDeviation*8 > m.Scale.FlatPlaneMaxDeviation {
		t.Fatalf("slope correction is ineffective: corrected=%f flat=%f",
			m.Scale.CorrectedMaxDeviation, m.Scale.FlatPlaneMaxDeviation)
	}
	total := m.PartitionVertexCounts[0] + m.PartitionVertexCounts[1] + m.PartitionVertexCounts[2]
	if total == 0 || m.PartitionVertexCounts[1]+m.PartitionVertexCounts[2] == 0 {
		t.Fatalf("unexpected partition counts: %v", m.PartitionVertexCounts)
	}
}
