package route

import (
	"math"
	"testing"
)

func TestSplineDerivativeMatchesFiniteDifference(t *testing.T) {
	spline := NewSpline(DefaultRoute(), true)
	const h = 1e-5
	for _, u := range []float64{0.01, 0.17, 0.33, 0.51, 0.74, 0.92} {
		analytic := spline.Derivative(u)
		numeric := spline.At(u + h).Sub(spline.At(u - h)).Mul(1 / (2 * h))
		if analytic.Sub(numeric).Len() > 1e-3 {
			t.Fatalf("derivative drift at u=%.2f: analytic=%v numeric=%v", u, analytic, numeric)
		}
	}
}

func TestWheelsTouchAndBodyClearsCutSlope(t *testing.T) {
	track := NewTrack(DefaultRoute())
	const samples = 720
	for i := 0; i <= samples; i++ {
		seconds := track.Duration() * float64(i) / samples
		car := track.PlaceVehicle(track.AtTime(seconds))
		for wheelIndex, wheel := range car.Wheels {
			ground := track.TerrainAt(car.State.Pose.Distance+wheel.LocalZ, LaneOffset+wheel.LocalX)
			gap := wheel.Center.Y - WheelRadius - ground
			if math.Abs(gap) > 1e-9 {
				t.Fatalf("wheel %d contact gap %.9f at t=%.3f", wheelIndex, gap, seconds)
			}
			if math.Abs(wheel.Contact.Y-ground) > 1e-9 {
				t.Fatalf("wheel %d contact point off road at t=%.3f", wheelIndex, seconds)
			}
		}
		if car.Clearance < BodyClearance-1e-9 {
			t.Fatalf("chassis entered slope at t=%.3f: clearance=%.6f", seconds, car.Clearance)
		}
		probes := [][2]float64{
			{-BodyWidth / 2, -BodyLength / 2}, {BodyWidth / 2, -BodyLength / 2},
			{BodyWidth / 2, BodyLength / 2}, {-BodyWidth / 2, BodyLength / 2},
		}
		for i, p := range car.BodyPoints {
			ground := track.TerrainAt(car.State.Pose.Distance+probes[i][1], LaneOffset+probes[i][0])
			if p.Y <= ground {
				t.Fatalf("body footprint intersects terrain at t=%.3f", seconds)
			}
		}
	}
}

func TestFramesAdvanceWithoutPositionJump(t *testing.T) {
	track := NewTrack(DefaultRoute())
	const dt = 0.02
	previous := track.AtTime(0)
	for seconds := dt; seconds < track.Duration(); seconds += dt {
		current := track.AtTime(seconds)
		delta := math.Mod(current.Pose.Distance-previous.Pose.Distance+track.TotalDistance(), track.TotalDistance())
		limit := (previous.Speed+current.Speed)*0.5*dt*1.4 + 0.02
		if delta > limit {
			t.Fatalf("position jump at t=%.2f: moved %.4f m, limit %.4f m", seconds, delta, limit)
		}
		previous = current
	}
}

func TestPauseFreezesRouteCursorAndFrames(t *testing.T) {
	track := NewTrack(DefaultRoute())
	playback := NewPlayback(track)
	playback.Seek(3.7)
	playback.Pause()
	before := playback.State()
	beforeFrames := playback.FrameStates(4, 0.36)

	playback.Advance(10)
	after := playback.State()
	afterFrames := playback.FrameStates(4, 0.36)

	if before.Time != after.Time || before.Progress != after.Progress {
		t.Fatalf("paused cursor moved: before t=%.4f p=%.6f, after t=%.4f p=%.6f",
			before.Time, before.Progress, after.Time, after.Progress)
	}
	for i := range beforeFrames {
		if beforeFrames[i].Time != afterFrames[i].Time || beforeFrames[i].Progress != afterFrames[i].Progress {
			t.Fatalf("paused frame %d moved", i)
		}
	}
}

func TestTimeInterpolationStaysInsideAdjacentKeys(t *testing.T) {
	track := NewTrack(DefaultRoute())
	if track.TotalDistance() < 100 || track.Duration() <= 0 {
		t.Fatalf("unexpected track metrics: distance=%.2f duration=%.2f", track.TotalDistance(), track.Duration())
	}
	for i := 0; i < 200; i++ {
		seconds := track.Duration() * float64(i) / 200
		state := track.AtTime(seconds)
		if state.Speed < MinSpeed-1e-9 || state.Speed > MaxSpeed+1e-9 {
			t.Fatalf("speed %.3f outside profile range at t=%.2f", state.Speed, seconds)
		}
		if state.Progress < 0 || state.Progress >= 1 {
			t.Fatalf("progress %.4f outside [0,1) at t=%.2f", state.Progress, seconds)
		}
	}
}
