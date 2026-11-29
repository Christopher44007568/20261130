package mri

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func writeTestPNG(t *testing.T, path string, value uint8) {
	t.Helper()
	img := image.NewGray(image.Rect(0, 0, 12, 12))
	for i := range img.Pix {
		img.Pix[i] = value
	}
	img.SetGray(6, 6, color.Gray{Y: 255})
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestLoadSeriesNumbersAndPositionsStayBound(t *testing.T) {
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "scan_012.png"), 70)
	writeTestPNG(t, filepath.Join(dir, "scan_010.png"), 50)
	writeTestPNG(t, filepath.Join(dir, "scan_011.png"), 60)
	s, err := LoadSeries(dir, LoadOptions{StartZMM: -7, SpacingMM: 2.5, Title: "input"})
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Slices) != 3 {
		t.Fatalf("层数错误: %d", len(s.Slices))
	}
	wantNumbers := []int{10, 11, 12}
	wantZ := []float64{-7, -4.5, -2}
	for i := range wantNumbers {
		if s.Slices[i].Number != wantNumbers[i] {
			t.Fatalf("切片编号错误: got %d want %d", s.Slices[i].Number, wantNumbers[i])
		}
		if s.Slices[i].PositionMM != wantZ[i] {
			t.Fatalf("切片 z 错误: got %.2f want %.2f", s.Slices[i].PositionMM, wantZ[i])
		}
	}
}

func TestLoadSeriesExplicitMetadata(t *testing.T) {
	dir := t.TempDir()
	writeTestPNG(t, filepath.Join(dir, "a.png"), 30)
	writeTestPNG(t, filepath.Join(dir, "b.png"), 80)
	meta := `{
		"title": "metadata series",
		"spacingMM": 4,
		"slices": [
			{"file":"b.png","number":7,"zMM":3.5},
			{"file":"a.png","number":6,"zMM":-0.5}
		]
	}`
	if err := os.WriteFile(filepath.Join(dir, "series.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := LoadSeries(dir, LoadOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if s.Slices[0].Number != 6 || s.Slices[0].PositionMM != -0.5 ||
		s.Slices[1].Number != 7 || s.Slices[1].PositionMM != 3.5 {
		t.Fatalf("显式切片号/z 未保持一致: %+v", s.Slices)
	}
}
