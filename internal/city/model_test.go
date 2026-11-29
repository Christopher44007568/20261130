package city

import (
	"encoding/json"
	"math"
	"testing"
)

func testRaw(count int, heights []float64) []RawBuilding {
	raw := make([]RawBuilding, count)
	for i := 0; i < count; i++ {
		x := float64(i%5) * 30
		z := float64(i/5) * 30
		h := 16 + float64(i%4)
		if i < len(heights) {
			h = heights[i]
		}
		raw[i] = RawBuilding{
			ID:      "T-" + string(rune('A'+i)),
			BlockID: "block",
			Footprint: []Vec2{
				{X: x, Z: z},
				{X: x + 10, Z: z},
				{X: x + 10, Z: z + 10},
				{X: x, Z: z + 10},
			},
			RawHeight: h,
			Style:     "flat",
		}
	}
	return raw
}

func TestExtremeHeightIsClampedAndRetained(t *testing.T) {
	raw := testRaw(12, []float64{18, 900, 21, 19, 20, 17, 23, 16, 22, 18, 21, 20})
	clean, stats := CleanBuildings(raw, DefaultCleanConfig())

	if len(clean) != len(raw) {
		t.Fatalf("retained %d buildings, want %d", len(clean), len(raw))
	}
	if clean[1].Anomaly == nil {
		t.Fatal("extreme height was not flagged")
	}
	if clean[1].Height >= 200 {
		t.Fatalf("extreme height %.1f was not clamped", clean[1].Height)
	}
	if clean[1].Height < 4 || clean[1].Height > 120 {
		t.Fatalf("clean height %.1f outside trust limits", clean[1].Height)
	}
	if stats.Anomalies != 1 {
		t.Fatalf("anomalies = %d, want 1", stats.Anomalies)
	}
	if stats.Dropped != 0 {
		t.Fatalf("dropped = %d, want 0", stats.Dropped)
	}
	if stats.CleanedMax > 120 {
		t.Fatalf("cleaned max %.1f exceeds hard ceiling", stats.CleanedMax)
	}
}

func TestInvalidHeightsGetVisibleFallback(t *testing.T) {
	raw := testRaw(10, []float64{18, -12, 0, math.NaN(), math.Inf(1), 21, 20, 19, 22, 17})
	clean, stats := CleanBuildings(raw, DefaultCleanConfig())
	if len(clean) != len(raw) {
		t.Fatalf("invalid heights removed buildings: got %d", len(clean))
	}
	for i := 1; i <= 4; i++ {
		if clean[i].Anomaly == nil {
			t.Fatalf("building %d was not flagged", i)
		}
		if clean[i].Height <= 0 || math.IsNaN(clean[i].Height) || math.IsInf(clean[i].Height, 0) {
			t.Fatalf("building %d has invalid fallback %.2f", i, clean[i].Height)
		}
	}
	if stats.Fallback != 4 {
		t.Fatalf("fallback = %d, want 4", stats.Fallback)
	}
}

func TestOrdinaryHeightsAreUntouched(t *testing.T) {
	heights := make([]float64, 24)
	for i := range heights {
		heights[i] = float64(10 + (i*3)%22)
	}
	clean, stats := CleanBuildings(testRaw(len(heights), heights), DefaultCleanConfig())
	if stats.Anomalies != 0 {
		t.Fatalf("ordinary skyline produced %d false anomalies", stats.Anomalies)
	}
	for i, building := range clean {
		if building.Height != heights[i] {
			t.Fatalf("building %d changed from %.1f to %.1f", i, heights[i], building.Height)
		}
	}
}

func TestGeneratedCityIsDeterministicAndRetainsFlags(t *testing.T) {
	first := Generate()
	second := Generate()
	a, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	if string(a) != string(b) {
		t.Fatal("generated city is not deterministic")
	}
	if first.Stats.Buildings == 0 || first.Stats.Anomalies < 4 {
		t.Fatalf("unexpected city stats: %+v", first.Stats)
	}
	if first.Stats.CleanedMax >= first.Stats.RawMax {
		t.Fatalf("cleaning did not reduce the ceiling: raw %.1f clean %.1f", first.Stats.RawMax, first.Stats.CleanedMax)
	}
	if first.Stats.Dropped != 0 {
		t.Fatalf("generated city dropped %d flagged buildings", first.Stats.Dropped)
	}

	flagged := 0
	for _, building := range first.Buildings {
		if len(building.Footprint) < 4 {
			t.Fatalf("building %s lost its footprint", building.ID)
		}
		if building.Height < 4 || building.Height > 120 {
			t.Fatalf("building %s height %.1f is outside limits", building.ID, building.Height)
		}
		if building.Anomaly != nil {
			flagged++
		}
	}
	if flagged != first.Stats.Anomalies {
		t.Fatalf("flagged count = %d, stats anomalies = %d", flagged, first.Stats.Anomalies)
	}
}

func TestTierForBlock(t *testing.T) {
	policy := LODPolicy{HighRatio: 0.48, MediumRatio: 0.82, Hysteresis: 0.06}
	camera := Camera{X: 0, Y: 100, Z: 0}
	if got := TierForBlock(Vec2{X: 30, Z: 0}, camera, 100, policy); got != TierHigh {
		t.Fatalf("near block tier = %d, want high", got)
	}
	if got := TierForBlock(Vec2{X: 60, Z: 0}, camera, 100, policy); got != TierMedium {
		t.Fatalf("middle block tier = %d, want medium", got)
	}
	if got := TierForBlock(Vec2{X: 95, Z: 0}, camera, 100, policy); got != TierLow {
		t.Fatalf("far block tier = %d, want low", got)
	}
}

func TestStableTierKeepsBoundaryBlockStable(t *testing.T) {
	policy := LODPolicy{HighRatio: 0.48, MediumRatio: 0.82, Hysteresis: 0.08}
	camera := Camera{X: 0, Y: 80, Z: 0}
	block := Vec2{X: 52, Z: 0}
	if got := StableTier(block, camera, 100, policy, TierHigh); got != TierHigh {
		t.Fatalf("boundary block dropped high too early: got %d", got)
	}
	far := Vec2{X: 60, Z: 0}
	if got := StableTier(far, camera, 100, policy, TierHigh); got != TierMedium {
		t.Fatalf("block beyond hysteresis stayed high: got %d", got)
	}
}

func TestPolygonAreaAndFootprintCopy(t *testing.T) {
	points := []Vec2{{X: 0, Z: 0}, {X: 8, Z: 0}, {X: 8, Z: 4}, {X: 0, Z: 4}}
	if got := polygonArea(points); got != 32 {
		t.Fatalf("area = %.1f, want 32", got)
	}
	bad := append(append([]Vec2(nil), points...), Vec2{X: math.NaN(), Z: 2})
	if got := len(CopyFootprint(bad)); got != 4 {
		t.Fatalf("copy retained %d finite points, want 4", got)
	}
}
