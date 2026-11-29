package monitor

import (
	"image"
	"math"
	"testing"
)

func TestFitAspectPreservesRequestedRatio(t *testing.T) {
	bounds := image.Rect(40, 20, 1240, 700)
	ratios := []float64{16.0 / 9.0, 2.39, 4.0 / 3.0, 1, 9.0 / 16.0, 1.85}
	for _, ratio := range ratios {
		frame := FitAspect(bounds, ratio)
		if !frame.In(bounds) {
			t.Fatalf("ratio %.2f frame %v is outside bounds %v", ratio, frame, bounds)
		}
		got := float64(frame.Dx()) / float64(frame.Dy())
		if math.Abs(got-ratio) > 0.003 {
			t.Errorf("ratio %.3f produced %.4f (%v)", ratio, got, frame)
		}
		left := frame.Min.X - bounds.Min.X
		right := bounds.Max.X - frame.Max.X
		top := frame.Min.Y - bounds.Min.Y
		bottom := bounds.Max.Y - frame.Max.Y
		if absInt(left-right) > 1 || absInt(top-bottom) > 1 {
			t.Errorf("frame is not centered: %v in %v", frame, bounds)
		}
	}
}

func TestFrameRectScalesBorderOnly(t *testing.T) {
	wide := FrameRect(1280, 720, 16.0/9.0)
	scope := FrameRect(1280, 720, 2.39)
	portrait := FrameRect(1280, 720, 9.0/16.0)

	if wide.Dy() <= scope.Dy() {
		t.Fatalf("expected scope height to shrink: wide=%v scope=%v", wide, scope)
	}
	if portrait.Dx() >= scope.Dx() {
		t.Fatalf("expected portrait width to shrink: scope=%v portrait=%v", scope, portrait)
	}
	if math.Abs(float64(scope.Dx())/float64(scope.Dy())-2.39) > 0.01 {
		t.Errorf("scope frame ratio = %.4f", float64(scope.Dx())/float64(scope.Dy()))
	}
	if scope.Max.Y >= 720 || scope.Min.Y <= 0 {
		t.Errorf("scope mask should have visible top/bottom bars: %v", scope)
	}
}

func TestSafeRectPercentages(t *testing.T) {
	frame := image.Rect(100, 50, 1100, 650)
	action := SafeRect(frame, 0.90)
	title := SafeRect(frame, 80)
	if math.Abs(float64(action.Dx())/float64(frame.Dx())-0.90) > 0.002 {
		t.Errorf("action width = %d / %d", action.Dx(), frame.Dx())
	}
	if math.Abs(float64(title.Dy())/float64(frame.Dy())-0.80) > 0.002 {
		t.Errorf("title height = %d / %d", title.Dy(), frame.Dy())
	}
	if !action.In(frame) || !title.In(action) {
		t.Errorf("safe rects are not nested: action=%v title=%v frame=%v", action, title, frame)
	}
}

func TestParseAspect(t *testing.T) {
	tests := map[string]float64{
		"16:9":   16.0 / 9.0,
		"2.39:1": 2.39,
		"4/3":    4.0 / 3.0,
		"1.85":   1.85,
		"9x16":   9.0 / 16.0,
	}
	for input, want := range tests {
		got, err := ParseAspect(input)
		if err != nil {
			t.Fatalf("ParseAspect(%q): %v", input, err)
		}
		if math.Abs(got.Ratio()-want) > 0.0001 {
			t.Errorf("ParseAspect(%q) = %.4f, want %.4f", input, got.Ratio(), want)
		}
	}
	for _, bad := range []string{"", "0:1", "6:1", "abc", "1:0"} {
		if _, err := ParseAspect(bad); err == nil {
			t.Errorf("ParseAspect(%q) unexpectedly succeeded", bad)
		}
	}
}

func TestFocusScaleIsReciprocalAndInvertible(t *testing.T) {
	scale := NewFocusScale()
	distances := []float64{MinFocusM, 0.5, 1, 3, 10, 50, math.Inf(1)}
	last := -1.0
	for _, distance := range distances {
		position := scale.Position(distance)
		if position <= last {
			t.Fatalf("position for %.2f is not increasing: %.3f", distance, position)
		}
		last = position
		if !math.IsInf(distance, 1) {
			if got := scale.Distance(position); math.Abs(got-distance)/distance > 1e-6 {
				t.Errorf("round trip %.4f -> %.4f", distance, got)
			}
		}
	}
	if !math.IsInf(scale.Distance(1), 1) {
		t.Error("right end of focus scale should be infinity")
	}
}

func TestLensProfilesOwnFocalLength(t *testing.T) {
	expected := map[string]float64{"prime32": 32, "prime50": 50, "prime85": 85}
	for id, focal := range expected {
		lens, ok := LookupLens(id)
		if !ok {
			t.Fatalf("missing lens %s", id)
		}
		if lens.FocalMM != focal {
			t.Errorf("%s focal = %.0f, want %.0f", id, lens.FocalMM, focal)
		}
	}
}

func TestDepthOfFieldBracketsFocus(t *testing.T) {
	lens := LensByID("prime50")
	near, far := depthOfField(lens, 3)
	if near >= 3 || far <= 3 {
		t.Fatalf("DOF does not bracket focus: %.3f..%.3f", near, far)
	}
	if near < 2.7 || far > 3.4 {
		t.Errorf("unexpected 50mm DOF: %.3f..%.3f", near, far)
	}
}

func TestRenderModesDifferAndKeepFraming(t *testing.T) {
	params := DefaultParams()
	params.Width = 640
	params.Height = 360
	raw := RenderOriginal(params, nil)
	monitor := RenderMonitor(params, nil)
	if raw.Bounds() != monitor.Bounds() {
		t.Fatalf("bounds differ: %v vs %v", raw.Bounds(), monitor.Bounds())
	}
	diff := 0
	for y := 0; y < 360; y += 8 {
		for x := 0; x < 640; x += 8 {
			if raw.RGBAAt(x, y) != monitor.RGBAAt(x, y) {
				diff++
			}
		}
	}
	if diff < 100 {
		t.Errorf("monitor overlay barely changed the plate: %d samples", diff)
	}
}

func TestAspectMaskBlacksOutsideFrame(t *testing.T) {
	params := DefaultParams()
	params.Width = 640
	params.Height = 360
	params.Aspect = Aspect{Label: "2.39:1", W: 2.39, H: 1}
	img := RenderMonitor(params, nil)
	frame := FrameRect(640, 360, 2.39)
	if got := img.RGBAAt(320, frame.Min.Y-2); got.R != 0 || got.G != 0 || got.B != 0 {
		t.Errorf("top mask pixel = %v, want black", got)
	}
	if got := img.RGBAAt(320, 180); got.R == 0 && got.G == 0 && got.B == 0 {
		t.Error("center of frame should retain the plate")
	}
}

func TestNormalizeKeepsInfinityFocus(t *testing.T) {
	params := DefaultParams()
	params.FocusM = math.Inf(1)
	params = params.Normalize()
	if !math.IsInf(params.FocusM, 1) {
		t.Fatalf("infinity focus was normalized to %v", params.FocusM)
	}
}
