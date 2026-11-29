package mri

import (
	"fmt"
	"math"
)

// Slice is one grayscale source image in acquisition order. Pixels are stored
// row-major with values in the source range [0, 1].
type Slice struct {
	Number     int
	PositionMM float64
	SourceName string
	Width      int
	Height     int
	Pixels     []float64
}

// Series keeps slice metadata next to the pixel data so that display order,
// slice number and physical position cannot drift apart.
type Series struct {
	Title       string
	Width       int
	Height      int
	SpacingMM   float64
	StartZMM    float64
	Slices      []Slice
	Synthetic   bool
	SourceLabel string
}

func (s Series) SliceCount() int {
	return len(s.Slices)
}

func (s Series) Validate() error {
	if len(s.Slices) < 2 {
		return fmt.Errorf("MRI 序列至少需要 2 个切片，当前为 %d", len(s.Slices))
	}
	if s.Width < 8 || s.Height < 8 {
		return fmt.Errorf("图像尺寸无效: %dx%d", s.Width, s.Height)
	}
	if !(s.SpacingMM > 0) || math.IsInf(s.SpacingMM, 0) {
		return fmt.Errorf("层间距必须为有限正数")
	}
	seenNumbers := make(map[int]bool, len(s.Slices))
	for i, sl := range s.Slices {
		if sl.Number <= 0 {
			return fmt.Errorf("切片编号必须为正整数，得到 %d", sl.Number)
		}
		if seenNumbers[sl.Number] {
			return fmt.Errorf("切片编号 %d 重复", sl.Number)
		}
		seenNumbers[sl.Number] = true
		if sl.Width != s.Width || sl.Height != s.Height {
			return fmt.Errorf("切片 %d 尺寸 %dx%d 与序列 %dx%d 不一致",
				sl.Number, sl.Width, sl.Height, s.Width, s.Height)
		}
		if len(sl.Pixels) != s.Width*s.Height {
			return fmt.Errorf("切片 %d 像素数量错误", sl.Number)
		}
		if i > 0 && sl.PositionMM <= s.Slices[i-1].PositionMM {
			return fmt.Errorf("切片编号与空间位置必须单调一致: #%d 位于 %.3f mm",
				sl.Number, sl.PositionMM)
		}
		if i > 0 && sl.Number <= s.Slices[i-1].Number {
			return fmt.Errorf("切片编号顺序与空间位置不一致: #%d 位于 %.3f mm",
				sl.Number, sl.PositionMM)
		}
	}
	return nil
}

// Frame is a display-ready slice at an integer or interpolated position.
type Frame struct {
	Position     float64
	ZMM          float64
	LowSlice     int
	HighSlice    int
	Alpha        float64
	Width        int
	Height       int
	Corrected    []float64
	Error        []float64
	MeanError    float64
	MaxError     float64
	Interpolated bool
}

func (f Frame) Bounds() (int, int, int, int) {
	return 0, 0, f.Width, f.Height
}
