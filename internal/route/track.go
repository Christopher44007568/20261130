package route

import (
	"math"
	"sort"
)

const (
	denseSamples = 2400
	MinSpeed     = 7.2
	MaxSpeed     = 17.5
)

// Pose is the arc-length sample used by terrain, camera and car placement.
type Pose struct {
	Position  Vec3
	Forward   Vec3
	Right     Vec3
	Up        Vec3
	U         float64
	Distance  float64
	Speed     float64
	Curvature float64
}

// State is a time sample. Every animated element is derived from this value;
// there is deliberately no second, independently advancing cursor.
type State struct {
	Pose     Pose
	Time     float64
	Speed    float64
	Progress float64
}

type Track struct {
	spline    *Spline
	u         []float64
	distance  []float64
	time      []float64
	curvature []float64
	speed     []float64
	total     float64
	duration  float64
}

func NewTrack(points []Vec3) *Track {
	s := NewSpline(points, true)
	n := denseSamples
	t := &Track{
		spline:    s,
		u:         make([]float64, n),
		distance:  make([]float64, n),
		time:      make([]float64, n),
		curvature: make([]float64, n),
		speed:     make([]float64, n),
	}

	var previous Vec3
	for i := 0; i < n; i++ {
		u := float64(i) / float64(n)
		p := s.At(u)
		t.u[i] = u
		if i > 0 {
			t.distance[i] = t.distance[i-1] + p.Sub(previous).Len()
		}
		previous = p
	}
	t.total = t.distance[n-1] + s.At(0).Sub(previous).Len()

	for i := 0; i < n; i++ {
		t.curvature[i] = t.rawCurvature(i)
	}
	t.curvature = movingAverage(t.curvature, 18)

	for i := 0; i < n; i++ {
		t.speed[i] = clamp(MaxSpeed-52*t.curvature[i], MinSpeed, MaxSpeed)
	}
	t.speed = movingAverage(t.speed, 28)

	for i := 0; i < n; i++ {
		if i == 0 {
			continue
		}
		ds := t.distance[i] - t.distance[i-1]
		t.time[i] = t.time[i-1] + ds/((t.speed[i-1]+t.speed[i])*0.5)
	}
	ds := t.total - t.distance[n-1]
	t.duration = t.time[n-1] + ds/((t.speed[n-1]+t.speed[0])*0.5)
	return t
}

func (t *Track) rawCurvature(i int) float64 {
	n := len(t.u)
	prev := (i - 1 + n) % n
	next := (i + 1) % n
	t0 := t.spline.Derivative(t.u[prev]).Normalized()
	t1 := t.spline.Derivative(t.u[next]).Normalized()
	ds := t.spline.At(t.u[next]).Sub(t.spline.At(t.u[prev])).Len()
	if ds < 1e-8 {
		return 0
	}
	return math.Acos(clamp(t0.Dot(t1), -1, 1)) / ds
}

func movingAverage(values []float64, radius int) []float64 {
	out := make([]float64, len(values))
	n := len(values)
	for i := range values {
		sum, count := 0.0, 0
		for d := -radius; d <= radius; d++ {
			sum += values[(i+d+n)%n]
			count++
		}
		out[i] = sum / float64(count)
	}
	return out
}

func (t *Track) TotalDistance() float64 { return t.total }
func (t *Track) Duration() float64      { return t.duration }

// AtDistance performs the arc-length interpolation and evaluates the analytic
// spline at the resulting curve parameter.
func (t *Track) AtDistance(distance float64) Pose {
	distance = math.Mod(distance, t.total)
	if distance < 0 {
		distance += t.total
	}
	n := len(t.u)
	i := sort.Search(n, func(i int) bool { return t.distance[i] > distance }) - 1
	if i < 0 {
		i = n - 1
	}
	next := (i + 1) % n
	start := t.distance[i]
	end := t.distance[next]
	if next == 0 {
		end = t.total
	}
	span := end - start
	f := 0.0
	if span > 1e-9 {
		f = (distance - start) / span
	}
	u := math.Mod(t.u[i]+f/float64(n), 1)
	pose := t.poseAtU(u)
	pose.Distance = distance
	pose.Speed = lerp(t.speed[i], t.speed[next], f)
	pose.Curvature = lerp(t.curvature[i], t.curvature[next], f)
	return pose
}

func (t *Track) poseAtU(u float64) Pose {
	p := t.spline.At(u)
	forward := t.spline.Derivative(u).Normalized()
	right := V(0, 1, 0).Cross(forward).Normalized()
	up := forward.Cross(right).Normalized()
	return Pose{Position: p, Forward: forward, Right: right, Up: up, U: u}
}

// AtTime interpolates between pre-integrated time keyframes and then resolves
// the vehicle pose by arc length.
func (t *Track) AtTime(seconds float64) State {
	seconds = math.Mod(seconds, t.duration)
	if seconds < 0 {
		seconds += t.duration
	}
	n := len(t.time)
	i := sort.Search(n, func(i int) bool { return t.time[i] > seconds }) - 1
	if i < 0 {
		i = n - 1
	}
	next := (i + 1) % n
	startTime := t.time[i]
	endTime := t.duration
	if next != 0 {
		endTime = t.time[next]
	}
	f := 0.0
	if endTime-startTime > 1e-9 {
		f = (seconds - startTime) / (endTime - startTime)
	}
	startDistance := t.distance[i]
	endDistance := t.total
	if next != 0 {
		endDistance = t.distance[next]
	}
	distance := lerp(startDistance, endDistance, f)
	pose := t.AtDistance(distance)
	speed := lerp(t.speed[i], t.speed[next], f)
	return State{
		Pose:     pose,
		Time:     seconds,
		Speed:    speed,
		Progress: distance / t.total,
	}
}

// Profile returns evenly spaced speed samples for the route colour band.
func (t *Track) Profile(count int) []State {
	if count < 2 {
		count = 2
	}
	out := make([]State, count)
	for i := range out {
		d := t.total * float64(i) / float64(count-1)
		p := t.AtDistance(d)
		out[i] = State{Pose: p, Speed: p.Speed, Progress: d / t.total}
	}
	return out
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

// DefaultRoute is a rolling mountain loop. The road climbs, falls and bends
// enough to expose frame-to-frame heading and elevation errors.
func DefaultRoute() []Vec3 {
	return []Vec3{
		V(-32.0, 10.2, -16.0),
		V(-18.0, 10.8, -26.0),
		V(-4.0, 11.7, -29.0),
		V(12.0, 12.2, -24.0),
		V(23.0, 12.9, -13.0),
		V(27.0, 13.5, 1.0),
		V(22.0, 14.0, 15.0),
		V(10.0, 14.2, 26.0),
		V(-4.0, 13.6, 29.0),
		V(-17.0, 13.0, 24.0),
		V(-27.0, 12.2, 13.0),
		V(-31.0, 11.3, 1.0),
	}
}
