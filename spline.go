package main

import (
	"errors"
	"fmt"
	"math"
)

// PathConfig controls the centreline geometry. All dimensions are metres.
type PathConfig struct {
	MinBendRadius      float64
	DesiredBendRadius  float64
	SampleStep         float64
	EndpointLead       float64
	NearConnectorZone  float64
	MaxConnectorAngle  float64
	FilletSegmentUsage float64
}

func (c PathConfig) withDefaults() PathConfig {
	if c.MinBendRadius <= 0 {
		c.MinBendRadius = 0.06
	}
	if c.DesiredBendRadius <= c.MinBendRadius {
		c.DesiredBendRadius = c.MinBendRadius * 1.12
	}
	if c.SampleStep <= 0 {
		c.SampleStep = 0.0025
	}
	if c.EndpointLead <= 0 {
		c.EndpointLead = 0.04
	}
	if c.NearConnectorZone <= 0 {
		c.NearConnectorZone = 0.05
	}
	if c.MaxConnectorAngle <= 0 {
		c.MaxConnectorAngle = 18 * math.Pi / 180
	}
	if c.FilletSegmentUsage <= 0 || c.FilletSegmentUsage >= 0.5 {
		c.FilletSegmentUsage = 0.45
	}
	return c
}

// CurveSegment is either a straight lead or a cubic arc approximating a circular
// fillet. BendRadius is zero for straight segments.
type CurveSegment struct {
	Kind       string
	P0, P1     Vec3
	P2, P3     Vec3
	Length     float64
	BendRadius float64
}

func (s CurveSegment) Eval(t float64) (p, d1, d2 Vec3) {
	t = clamp01(t)
	if s.Kind == "line" {
		p = s.P0.Lerp(s.P3, t)
		d1 = s.P3.Sub(s.P0)
		return p, d1, Vec3{}
	}
	u := 1 - t
	p = s.P0.Mul(u * u * u).
		Add(s.P1.Mul(3 * u * u * t)).
		Add(s.P2.Mul(3 * u * t * t)).
		Add(s.P3.Mul(t * t * t))
	d1 = s.P1.Sub(s.P0).Mul(3 * u * u).
		Add(s.P2.Sub(s.P1).Mul(6 * u * t)).
		Add(s.P3.Sub(s.P2).Mul(3 * t * t))
	d2 = s.P0.Mul(6 * u).
		Add(s.P1.Mul(6*t - 12*u)).
		Add(s.P2.Mul(6*u - 12*t)).
		Add(s.P3.Mul(6 * t))
	return p, d1, d2
}

type PathSample struct {
	S         float64
	P         Vec3
	T         Vec3
	Curvature float64
	Radius    float64
	Heat      float64
	Segment   int
}

type CablePath struct {
	Anchors   []Vec3
	Segments  []CurveSegment
	Samples   []PathSample
	Length    float64
	MinRadius float64
	Config    PathConfig
}

var (
	ErrEndpointReversal = errors.New("path reverses direction at a waypoint")
	ErrBendTooTight     = errors.New("waypoint spacing cannot satisfy minimum bend radius")
)

// BuildRoundedPath creates a G1-continuous path. Each interior corner becomes a
// cubic approximation of a circular fillet. Endpoint tangents are inherited from
// the first and last straight segments, which the router locks to connector axes.
func BuildRoundedPath(anchors []Vec3, cfg PathConfig) (*CablePath, error) {
	cfg = cfg.withDefaults()
	if len(anchors) < 2 {
		return nil, fmt.Errorf("path needs at least two anchors")
	}
	for i := range anchors {
		if !finiteVec(anchors[i]) {
			return nil, fmt.Errorf("anchor %d is not finite", i)
		}
	}

	path := &CablePath{Anchors: append([]Vec3(nil), anchors...), Config: cfg}
	cur := anchors[0]
	for i := 1; i < len(anchors)-1; i++ {
		a, b, c := anchors[i-1], anchors[i], anchors[i+1]
		lin := b.Sub(a)
		lout := c.Sub(b)
		if lin.Len() < 1e-9 || lout.Len() < 1e-9 {
			return nil, fmt.Errorf("zero-length path leg at anchor %d", i)
		}
		lin, lout = lin.Normalize(), lout.Normalize()
		cosTheta := clamp(lin.Dot(lout), -1, 1)
		theta := math.Acos(cosTheta)
		if math.Pi-theta < 1e-4 {
			return nil, fmt.Errorf("%w: anchor %d", ErrEndpointReversal, i)
		}
		if theta < 1e-4 {
			continue
		}

		halves := math.Tan(theta / 2)
		minLeg := math.Min(a.Distance(b), b.Distance(c))
		maxRadius := cfg.FilletSegmentUsage * minLeg / halves
		radius := math.Min(cfg.DesiredBendRadius, maxRadius)
		if radius+1e-9 < cfg.MinBendRadius {
			return nil, fmt.Errorf("%w: corner %d allows R=%.1f mm, need %.1f mm",
				ErrBendTooTight, i, radius*1000, cfg.MinBendRadius*1000)
		}
		tangentLen := radius * halves
		start := b.Sub(lin.Mul(tangentLen))
		end := b.Add(lout.Mul(tangentLen))
		if err := path.addLine(cur, start); err != nil {
			return nil, err
		}
		handle := (4.0 / 3.0) * radius * math.Tan(theta/4)
		arc := CurveSegment{
			Kind:       "arc",
			P0:         start,
			P1:         start.Add(lin.Mul(handle)),
			P2:         end.Sub(lout.Mul(handle)),
			P3:         end,
			BendRadius: radius,
		}
		arc.Length = approxBezierLength(arc)
		if arc.Length < 1e-9 {
			return nil, fmt.Errorf("degenerate fillet at anchor %d", i)
		}
		path.Segments = append(path.Segments, arc)
		cur = end
	}
	if err := path.addLine(cur, anchors[len(anchors)-1]); err != nil {
		return nil, err
	}
	if len(path.Segments) == 0 {
		return nil, fmt.Errorf("path has no length")
	}
	path.buildSamples()
	return path, nil
}

func (p *CablePath) addLine(a, b Vec3) error {
	d := a.Distance(b)
	if d < 1e-10 {
		return nil
	}
	p.Segments = append(p.Segments, CurveSegment{
		Kind: "line", P0: a, P3: b, Length: d,
	})
	return nil
}

func approxBezierLength(s CurveSegment) float64 {
	const n = 64
	last, _, _ := s.Eval(0)
	total := 0.0
	for i := 1; i <= n; i++ {
		next, _, _ := s.Eval(float64(i) / n)
		total += last.Distance(next)
		last = next
	}
	return total
}

func (p *CablePath) buildSamples() {
	step := p.Config.SampleStep
	total := 0.0
	var samples []PathSample
	for si, seg := range p.Segments {
		n := int(math.Ceil(seg.Length / step))
		if n < 4 && seg.Kind == "arc" {
			n = 8
		}
		if n < 1 {
			n = 1
		}
		for k := 0; k <= n; k++ {
			if si > 0 && k == 0 {
				continue
			}
			u := float64(k) / float64(n)
			pos, d1, d2 := seg.Eval(u)
			tangent := d1.Normalize()
			curvature := 0.0
			if speed := d1.Len(); speed > 1e-12 {
				curvature = d1.Cross(d2).Len() / (speed * speed * speed)
			}
			radius := math.Inf(1)
			if curvature > 1e-10 {
				radius = 1 / curvature
			}
			if k > 0 {
				total += samples[len(samples)-1].P.Distance(pos)
			}
			heat := 0.0
			if !math.IsInf(radius, 1) {
				heat = clamp01(p.Config.MinBendRadius / radius)
			}
			samples = append(samples, PathSample{
				S: total, P: pos, T: tangent, Curvature: curvature,
				Radius: radius, Heat: heat, Segment: si,
			})
		}
	}
	p.Length = total
	p.Samples = samples
	p.MinRadius = math.Inf(1)
	for _, s := range samples {
		if s.Radius < p.MinRadius {
			p.MinRadius = s.Radius
		}
	}
}

// Resample returns a uniformly spaced version of the centreline. It is used for
// the tube mesh, independently of the denser collision/curvature samples.
func (p *CablePath) Resample(step float64) []PathSample {
	if len(p.Samples) == 0 || p.Length <= 0 || step <= 0 {
		return nil
	}
	n := int(math.Ceil(p.Length/step)) + 1
	if n < 2 {
		n = 2
	}
	out := make([]PathSample, 0, n)
	j := 0
	for i := 0; i < n; i++ {
		target := p.Length * float64(i) / float64(n-1)
		for j+1 < len(p.Samples) && p.Samples[j+1].S < target {
			j++
		}
		if j+1 >= len(p.Samples) {
			out = append(out, p.Samples[len(p.Samples)-1])
			continue
		}
		a, b := p.Samples[j], p.Samples[j+1]
		span := b.S - a.S
		u := 0.0
		if span > 1e-12 {
			u = clamp01((target - a.S) / span)
		}
		out = append(out, PathSample{
			S:         target,
			P:         a.P.Lerp(b.P, u),
			T:         a.T.Lerp(b.T, u).Normalize(),
			Curvature: lerp(a.Curvature, b.Curvature, u),
			Radius:    lerpFinite(a.Radius, b.Radius, u),
			Heat:      lerp(a.Heat, b.Heat, u),
			Segment:   a.Segment,
		})
	}
	return out
}

func lerpFinite(a, b, t float64) float64 {
	if math.IsInf(a, 1) && math.IsInf(b, 1) {
		return math.Inf(1)
	}
	if math.IsInf(a, 1) {
		return b
	}
	if math.IsInf(b, 1) {
		return a
	}
	return lerp(a, b, t)
}

func finiteVec(v Vec3) bool {
	return !math.IsNaN(v.X) && !math.IsInf(v.X, 0) &&
		!math.IsNaN(v.Y) && !math.IsInf(v.Y, 0) &&
		!math.IsNaN(v.Z) && !math.IsInf(v.Z, 0)
}
