package main

import (
	"image/color"
	"math"
	"testing"
)

func TestProjectionRoundTrip(t *testing.T) {
	for _, z := range []int{4, 5, 6} {
		for _, p := range []point{{118.3, 24.5}, {122.0, 30.0}, {110.5, 20.1}} {
			x, y := lonLatToGlobalPixel(p.lon, p.lat, z)
			lon, lat := globalPixelToLonLat(x, y, z)
			if math.Abs(lon-p.lon) > 1e-9 || math.Abs(lat-p.lat) > 1e-9 {
				t.Errorf("z=%d roundtrip (%v) -> (%v, %v)", z, p, lon, lat)
			}
		}
	}
}

// 强回波各档必须映射到不同颜色，不允许截成同一红块。
func TestStrongEchoBinsAreDistinct(t *testing.T) {
	seen := map[color.RGBA]float64{}
	for _, dbz := range []float64{50, 55, 60, 65, 70} {
		c, ok := colorForDBZ(dbz)
		if !ok {
			t.Fatalf("%.0f dBZ should have a color", dbz)
		}
		if prev, dup := seen[c]; dup {
			t.Errorf("%.0f dBZ and %.0f dBZ share color %v", prev, dbz, c)
		}
		seen[c] = dbz
	}
}

func TestColorForDBZThresholds(t *testing.T) {
	if _, ok := colorForDBZ(4.9); ok {
		t.Error("below 5 dBZ should be transparent")
	}
	c5, _ := colorForDBZ(5.0)
	c10, _ := colorForDBZ(10.0)
	if c5 == c10 {
		t.Error("5 and 10 dBZ should be different bins")
	}
	c70, _ := colorForDBZ(70.0)
	c100, _ := colorForDBZ(100.0)
	if c70 != c100 {
		t.Error("above 70 dBZ should clamp to top bin")
	}
}

// 几何与色标解耦：替换色标颜色后，回波掩膜（哪些位置有回波）
// 必须逐点一致，即图例更新不会引起雨带漂移。
func TestEchoMaskInvariantToPalette(t *testing.T) {
	mask := func() []bool {
		m := make([]bool, 0, 61*41)
		for lat := 20.0; lat <= 40.0; lat += 0.5 {
			for lon := 110.0; lon <= 128.0; lon += 0.3 {
				_, ok := colorForDBZ(reflectivity(lon, lat, 3))
				m = append(m, ok)
			}
		}
		return m
	}
	before := mask()
	saved := make([]color.RGBA, len(bins))
	for i, b := range bins {
		saved[i] = b.rgba
		bins[i].rgba = color.RGBA{uint8(255 - i*17), uint8(i * 17), 0x7f, 0xff}
	}
	defer func() {
		for i := range bins {
			bins[i].rgba = saved[i]
		}
	}()
	after := mask()
	for i := range before {
		if before[i] != after[i] {
			t.Fatalf("echo mask changed at sample %d after palette swap", i)
		}
	}
}

func TestLandSeaBoundary(t *testing.T) {
	cases := []struct {
		p    point
		want bool
	}{
		{point{109.8, 19.0}, true},    // 海南岛
		{point{110.4, 20.6}, true},    // 雷州半岛
		{point{110.35, 19.95}, false}, // 琼州海峡
		{point{121.4, 24.0}, true},    // 台湾
		{point{115.0, 30.0}, true},    // 内陆
		{point{125.0, 30.0}, false},   // 东海
		{point{112.0, 18.0}, false},   // 南海
		{point{108.0, 20.8}, false},   // 北部湾
	}
	for _, c := range cases {
		if got := isLand(c.p.lon, c.p.lat); got != c.want {
			t.Errorf("isLand(%.2f, %.2f) = %v, want %v", c.p.lon, c.p.lat, got, c.want)
		}
	}
}

// 雨带随时间片东移，且同一时刻不同缩放级别投影位置一致。
func TestBandMovesEastOverTime(t *testing.T) {
	lat := 28.0
	if bandCenter(lat, 0) >= bandCenter(lat, 7) {
		t.Error("band should move east over time")
	}
	lon := bandCenter(lat, 3)
	x4, _ := lonLatToGlobalPixel(lon, lat, 4)
	x5, _ := lonLatToGlobalPixel(lon, lat, 5)
	if math.Abs(x4*2-x5) > 1e-9 {
		t.Error("same geo point must project consistently across zooms")
	}
}
