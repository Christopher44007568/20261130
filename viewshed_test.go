package main

import (
	"math"
	"testing"
)

// 关闭起伏、替换山峰，返回恢复函数，获得确定性测试几何。
func flatWorld(ps []peak) func() {
	savedPeaks, savedA1, savedA2 := peaks, baseAmp1, baseAmp2
	peaks, baseAmp1, baseAmp2 = ps, 0, 0
	return func() { peaks, baseAmp1, baseAmp2 = savedPeaks, savedA1, savedA2 }
}

// 平坦地形上（无视点自身脚下），所有方位都应当可见。
func TestFlatTerrainAllVisible(t *testing.T) {
	defer flatWorld(nil)()

	v := ComputeViewshed(0, 0, 2, 360)
	for i, h := range v.Horizon {
		if h > 1e-6 {
			t.Fatalf("ray %d: horizon %.6f rad too high on flat terrain", i, h)
		}
	}
}

// 单一高峰正后方的点必须落在遮蔽带内，峰前的点必须可见。
func TestPeakShadow(t *testing.T) {
	defer flatWorld([]peak{{1000, 0, 500, 100}})()

	v := ComputeViewshed(0, 0, 2, 720)

	if !v.Visible(500, 0) {
		t.Fatal("point in front of peak should be visible")
	}
	if v.Visible(1800, 0) {
		t.Fatal("point behind peak should be occluded")
	}
	bands := v.Bands(0)
	if len(bands) == 0 {
		t.Fatal("expected at least one shadow band behind the peak")
	}
	inBand := false
	for _, b := range bands {
		if 1800 >= b.Start && 1800 < b.End {
			inBand = true
		}
	}
	if !inBand {
		t.Fatalf("1800m should lie inside a shadow band, got %+v", bands)
	}
	// 垂直于山脊方向不受影响。
	if !v.Visible(0, 1800) {
		t.Fatal("point off-axis should remain visible")
	}
}

// 远峰不得被裁剪：20km 外的高峰必须抬升该方位的地平线。
func TestDistantPeakNotClipped(t *testing.T) {
	defer flatWorld([]peak{{20000, 0, 3000, 400}})()

	v := ComputeViewshed(0, 0, 2, 720)
	h := v.horizonAt(0, 20000)
	want := math.Atan2(3000-Height(0, 0)-2, 20000)
	if h < want*0.8 {
		t.Fatalf("distant peak clipped: horizon %.4f rad, want ~%.4f rad", h, want)
	}
	// 远峰背后的点应被它遮蔽。
	if v.Visible(24000, 0) {
		t.Fatal("point behind distant peak should be occluded")
	}
}

// 观测高度升高后，原先被遮蔽的点应变得可见。
func TestEyeHeightEffect(t *testing.T) {
	defer flatWorld([]peak{{1000, 0, 100, 120}})()

	low := ComputeViewshed(0, 0, 2, 720)
	high := ComputeViewshed(0, 0, 300, 720)
	if low.Visible(1600, 0) {
		t.Fatal("low observer should not see behind the ridge")
	}
	if !high.Visible(1600, 0) {
		t.Fatal("raised observer should see over the ridge")
	}
}
