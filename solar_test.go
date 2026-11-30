package main

import (
	"math"
	"testing"
)

func TestMomentsMatchShanghaiGeometry(t *testing.T) {
	wantAlt := []float64{3.40, 21.56, 35.38, 34.99, 20.47, 3.38}
	wantAz := []float64{117.72, 134.47, 163.10, 198.51, 226.78, 242.21}
	for i, minute := range momentMinutes {
		sun := solarPosition(float64(minute))
		if math.Abs(sun.Altitude-wantAlt[i]) > 0.08 {
			t.Fatalf("moment %d altitude: got %.3f want %.3f",
				i, sun.Altitude, wantAlt[i])
		}
		if math.Abs(sun.Azimuth-wantAz[i]) > 0.08 {
			t.Fatalf("moment %d azimuth: got %.3f want %.3f",
				i, sun.Azimuth, wantAz[i])
		}
	}
}

func TestMinuteTimelineHasNoAngularJumps(t *testing.T) {
	prev := sunDirection(-0.83, 116.0)
	for minute := 6*60 + 35; minute <= 16*60+52; minute++ {
		sun := solarPosition(float64(minute))
		dot := clampFloat(prev.Dot(sun.Dir), -1, 1)
		angle := math.Acos(dot) / radiansPerDegree
		// Azimuth changes fastest at low elevation; per-minute motion remains
		// smooth and well below a discontinuity even at sunrise.
		if angle > 1.5 {
			t.Fatalf("sun direction jumped %.3f degrees at minute %d", angle, minute)
		}
		prev = sun.Dir
	}
}

func TestShadowLengthNearHorizon(t *testing.T) {
	const high = 3.4
	ratio := shadowLengthRatio(high)
	if math.Abs(ratio-1/math.Tan(high*radiansPerDegree)) > 1e-9 {
		t.Fatalf("unexpected shadow ratio %.4f", ratio)
	}
	if shadowLengthRatio(-0.5) != shadowLengthRatio(0) {
		t.Fatal("shadow length has a sentinel discontinuity at the horizon")
	}
}

func TestGlassPreservesTransmittedBackground(t *testing.T) {
	light := &renderLight{
		Sun:    solarPosition(float64(momentMinutes[2])),
		Camera: newCamera(V(0, 3, 25), V(0, 4, 0), 40, 600, 440),
	}
	hit := surfaceHit{World: V(0, 3, 3), Normal: V(0, 0, 1), Mat: matGlass}
	dark := glassOverlay(hit, C(0, 0, 0), light).R
	bright := glassOverlay(hit, C(1, 1, 1), light).R
	if bright-dark < 0.20 {
		t.Fatalf("glass ignored transmitted background: delta %.3f", bright-dark)
	}
}
