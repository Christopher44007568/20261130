package mri

import (
	"math"
	"testing"
)

func testSeries(gains []float64) Series {
	const size = 72
	s := Series{
		Title:     "test",
		Width:     size,
		Height:    size,
		SpacingMM: 5,
		StartZMM:  -float64(len(gains)-1) * 2.5,
	}
	for i, gain := range gains {
		pixels := make([]float64, size*size)
		for y := 0; y < size; y++ {
			for x := 0; x < size; x++ {
				dx := float64(x-size/2) / (size * 0.39)
				dy := float64(y-size/2) / (size * 0.42)
				if dx*dx+dy*dy > 1 {
					continue
				}
				v := 0.48
				if y > size/2 {
					v = 0.38
				}
				// A compact lesion occupies <1% of the image. It must not pull
				// the exposure estimate toward a global average.
				if x >= 46 && x <= 51 && y >= 27 && y <= 32 {
					v = 0.94
				}
				pixels[y*size+x] = clamp01(v*gain + 0.003*float64(i))
			}
		}
		s.Slices = append(s.Slices, Slice{
			Number:     i + 1,
			PositionMM: s.StartZMM + float64(i)*s.SpacingMM,
			Width:      size,
			Height:     size,
			Pixels:     pixels,
		})
	}
	return s
}

func TestProcessAlignedTissueAndPreservesLesion(t *testing.T) {
	source := testSeries([]float64{0.58, 1.0, 1.43})
	p, err := Process(source)
	if err != nil {
		t.Fatal(err)
	}
	var medians []float64
	for i := range p.Corrected {
		est := estimateSlice(Slice{
			Number: p.Corrected[i].Number,
			Width:  p.Corrected[i].Width,
			Height: p.Corrected[i].Height,
			Pixels: p.Corrected[i].Pixels,
		})
		medians = append(medians, est.BodyMedian)
	}
	spread := medians[2] - medians[0]
	if math.Abs(spread) > 0.025 {
		t.Fatalf("校正后体部中位数仍随曝光漂移: %v", medians)
	}

	for _, sl := range p.Corrected {
		lesion := sl.Pixels[29*sl.Width+48]
		tissue := sl.Pixels[29*sl.Width+20]
		lesionDisplay := p.Window.Apply(lesion)
		tissueDisplay := p.Window.Apply(tissue)
		if lesionDisplay < 0.93 || lesionDisplay-tissueDisplay < 0.28 {
			t.Fatalf("病灶亮度被压平: lesion=%.3f tissue=%.3f (slice %d)",
				lesionDisplay, tissueDisplay, sl.Number)
		}
	}
}

func TestInterpolationKeepsHyperintenseStructureBright(t *testing.T) {
	p := &ProcessedSeries{
		Window: DefaultWindow(),
		Corrected: []Slice{
			{Number: 1, PositionMM: 0, Width: 5, Height: 5,
				Pixels: []float64{0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.95, 0.3, 0.3, 0.3, 0.3}},
			{Number: 2, PositionMM: 5, Width: 5, Height: 5,
				Pixels: []float64{0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3, 0.3}},
		},
		Errors: []Slice{
			{Number: 1, Width: 5, Height: 5, Pixels: make([]float64, 12)},
			{Number: 2, Width: 5, Height: 5, Pixels: make([]float64, 12)},
		},
	}
	frame := p.FrameAtZ(2.5)
	got := frame.Corrected[7]
	linear := (0.95 + 0.3) / 2
	if !frame.Interpolated {
		t.Fatal("z=2.5 应产生相邻插值帧")
	}
	if got <= linear || got < 0.95*0.62 {
		t.Fatalf("插值抹掉了病灶亮度: got=%.3f linear=%.3f", got, linear)
	}
	if frame.LowSlice != 1 || frame.HighSlice != 2 || frame.ZMM != 2.5 {
		t.Fatalf("插值层序/位置错误: %+v", frame)
	}
}

func TestFrameUsesPhysicalZForAdjacentSlices(t *testing.T) {
	source := testSeries([]float64{1, 1, 1})
	source.Slices[1].PositionMM = -4
	source.Slices[2].PositionMM = 8
	p, err := Process(source)
	if err != nil {
		t.Fatal(err)
	}
	frame := p.FrameAtZ(2)
	if frame.LowSlice != 2 || frame.HighSlice != 3 {
		t.Fatalf("应按 z 选择相邻层，得到 %d-%d", frame.LowSlice, frame.HighSlice)
	}
	if math.Abs(frame.ZMM-2) > 1e-9 || math.Abs(frame.Alpha-0.5) > 1e-9 {
		t.Fatalf("物理位置插值错误: z=%.3f alpha=%.3f", frame.ZMM, frame.Alpha)
	}
}

func TestWindowIsMonotonic(t *testing.T) {
	w := Window{Background: 0.05, TissueLow: 0.2, TissueMedian: 0.4, TissueHigh: 0.7, DisplayHigh: 0.9}
	last := -1.0
	for i := 0; i <= 1000; i++ {
		v := float64(i) / 1000
		out := w.Apply(v)
		if out < last-1e-12 {
			t.Fatalf("组织窗不是单调映射: %.3f -> %.3f", v, out)
		}
		last = out
	}
}
