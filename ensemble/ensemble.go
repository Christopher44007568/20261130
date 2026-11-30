// Package ensemble models forecast members, aligns them onto a common time
// grid and derives the consensus track, uncertainty envelope and outliers.
package ensemble

import (
	"math"
	"sort"
	"time"

	"ensglobe/geo"
)

// Sample is one observed position of a forecast member.
type Sample struct {
	Time time.Time
	Pos  geo.LatLon
}

// Member is one forecast trajectory with its own reporting schedule.
type Member struct {
	ID      int
	Samples []Sample
	Outlier bool
}

// Frame holds every member position at one aligned time. Missing members are
// simply absent from the Points map instead of being forward-filled, which
// keeps shorter runs from inventing data.
type Frame struct {
	Time   time.Time
	Points map[int]geo.Vec3
}

// Aligned is a time-regularized ensemble.
type Aligned struct {
	Times   []time.Time
	Frames  []Frame
	MemberN int
}

// Align resamples all members onto a common step using great-circle
// interpolation. Members with different start times, cadences and lengths are
// merged without shifting their physical timestamps.
func Align(members []Member, step time.Duration) Aligned {
	if len(members) == 0 {
		return Aligned{}
	}
	start, end := members[0].Samples[0].Time, members[0].Samples[0].Time
	for _, m := range members {
		for _, s := range m.Samples {
			if s.Time.Before(start) {
				start = s.Time
			}
			if s.Time.After(end) {
				end = s.Time
			}
		}
	}
	var times []time.Time
	for t := start; !t.After(end); t = t.Add(step) {
		times = append(times, t)
	}
	if times[len(times)-1] != end {
		times = append(times, end)
	}
	frames := make([]Frame, len(times))
	for fi, t := range times {
		frames[fi] = Frame{Time: t, Points: map[int]geo.Vec3{}}
	}
	for _, m := range members {
		interp := sampler(m.Samples)
		for fi, t := range times {
			if v, ok := interp(t); ok {
				frames[fi].Points[m.ID] = v
			}
		}
	}
	return Aligned{Times: times, Frames: frames, MemberN: len(members)}
}

// sampler returns a closure that interpolates a member at an arbitrary time.
func sampler(samples []Sample) func(time.Time) (geo.Vec3, bool) {
	times := make([]time.Time, len(samples))
	vecs := make([]geo.Vec3, len(samples))
	for i, s := range samples {
		times[i] = s.Time
		vecs[i] = s.Pos.Vec()
	}
	return func(t time.Time) (geo.Vec3, bool) {
		if t.Before(times[0]) || t.After(times[len(times)-1]) {
			return geo.Vec3{}, false
		}
		i := sort.Search(len(times), func(i int) bool { return !times[i].Before(t) })
		if i < len(times) && times[i].Equal(t) {
			return vecs[i], true
		}
		i--
		span := times[i+1].Sub(times[i]).Seconds()
		frac := t.Sub(times[i]).Seconds() / span
		return geo.Slerp(vecs[i], vecs[i+1], frac), true
	}
}

// Stats is the per-frame consensus and spread information.
type Stats struct {
	Mean     geo.Vec3
	Along    geo.Vec3
	Normal   geo.Vec3
	Radius   float64
	MaxDev   float64
	Count    int
	HasValue bool
}

// Analyze computes a consensus track and an angular uncertainty radius per
// frame. The radius is the 90th percentile of member deviations so a single
// extreme outlier cannot inflate the whole envelope. Tangent normals are
// propagated with a continuous sign, otherwise a recurving track would flip
// the band left/right from frame to frame and twist the envelope into spikes.
func Analyze(a Aligned) []Stats {
	out := make([]Stats, len(a.Frames))
	type frameData struct {
		index int
		mean  geo.Vec3
		devs  []float64
	}
	var valid []frameData
	for i, f := range a.Frames {
		pts := make([]geo.Vec3, 0, len(f.Points))
		for _, v := range f.Points {
			pts = append(pts, v)
		}
		if len(pts) < 2 {
			continue
		}
		mean, ok := geo.MeanVec(pts)
		if !ok {
			continue
		}
		devs := make([]float64, len(pts))
		var sum, max float64
		for j, p := range pts {
			d := geo.Angular(mean, p)
			devs[j] = d
			sum += d
			if d > max {
				max = d
			}
		}
		sort.Float64s(devs)
		out[i] = Stats{
			Mean:     mean,
			Radius:   percentile(devs, 0.9),
			MaxDev:   max,
			Count:    len(pts),
			HasValue: true,
		}
		valid = append(valid, frameData{index: i, mean: mean, devs: devs})
	}
	if len(valid) < 2 {
		return out
	}

	// Smooth the consensus path with a centered 1-2-1 filter. Smoothing is
	// done on normalized vector sums, which stays well defined away from
	// antipodal points.
	smoothed := make([]geo.Vec3, len(valid))
	for i, fd := range valid {
		sum := fd.mean
		weight := 1.0
		if i > 0 {
			sum = sum.Add(valid[i-1].mean.Scale(0.5))
			weight += 0.5
		}
		if i+1 < len(valid) {
			sum = sum.Add(valid[i+1].mean.Scale(0.5))
			weight += 0.5
		}
		smoothed[i] = sum.Scale(1 / weight).Normalized()
	}

	var previousNormal geo.Vec3
	for i, fd := range valid {
		prev, next := smoothed[i], smoothed[i]
		if i > 0 {
			prev = smoothed[i-1]
		}
		if i+1 < len(smoothed) {
			next = smoothed[i+1]
		}
		along := next.Sub(prev)
		if along.Norm() < 1e-12 {
			along = next.Sub(fd.mean)
		}
		normal := geo.TangentNormal(fd.mean, along)
		// Keep a single left/right convention across the whole track.
		if previousNormal.Norm() > 0 && normal.Dot(previousNormal) < 0 {
			normal = normal.Scale(-1)
		}
		previousNormal = normal

		radius := percentile(fd.devs, 0.9)
		if i > 0 {
			radius = 0.7*radius + 0.3*out[valid[i-1].index].Radius
		}
		st := out[fd.index]
		st.Mean = smoothed[i]
		st.Along = along.Normalized()
		st.Normal = normal
		st.Radius = radius
		out[fd.index] = st
	}
	return out
}

// percentile returns the linearly interpolated quantile of sorted data.
func percentile(sorted []float64, q float64) float64 {
	if len(sorted) == 1 {
		return sorted[0]
	}
	pos := q * float64(len(sorted)-1)
	lo := int(math.Floor(pos))
	hi := lo + 1
	if hi >= len(sorted) {
		return sorted[len(sorted)-1]
	}
	return sorted[lo] + (sorted[hi]-sorted[lo])*(pos-float64(lo))
}

// MarkOutliers flags members whose median angular distance from the frame
// consensus exceeds a robust threshold built from the median absolute
// deviation. Outliers stay in the dataset; callers only change their style.
func MarkOutliers(members []Member, a Aligned, stats []Stats) {
	meds := make([]float64, len(members))
	for mi, m := range members {
		var devs []float64
		for fi, f := range a.Frames {
			if !stats[fi].HasValue {
				continue
			}
			if v, ok := f.Points[m.ID]; ok {
				devs = append(devs, geo.Angular(stats[fi].Mean, v))
			}
		}
		if len(devs) == 0 {
			continue
		}
		sort.Float64s(devs)
		meds[mi] = devs[len(devs)/2]
	}
	ref := append([]float64(nil), meds...)
	sort.Float64s(ref)
	median := ref[len(ref)/2]
	abs := make([]float64, len(ref))
	for i, v := range ref {
		abs[i] = math.Abs(v - median)
	}
	sort.Float64s(abs)
	mad := abs[len(abs)/2]
	threshold := median + 2.5*math.Max(mad, 1e-6)
	for i := range members {
		members[i].Outlier = meds[i] > threshold
	}
}
