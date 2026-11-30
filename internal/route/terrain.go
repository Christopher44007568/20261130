package route

import "math"

const (
	RoadHalfWidth = 3.25
	ShoulderWidth = 0.85
)

// TerrainAt returns the ground height at a station and signed lateral offset.
// Positive lateral is the downhill (right) side; negative is the cut slope.
func (t *Track) TerrainAt(distance, lateral float64) float64 {
	pose := t.AtDistance(distance)
	base := pose.Position.Y
	a := math.Abs(lateral)

	switch {
	case a <= RoadHalfWidth:
		// A subtle crown drains the road without creating wheel-height jitter.
		return base - 0.035*a
	case a <= RoadHalfWidth+ShoulderWidth:
		shoulder := a - RoadHalfWidth
		if lateral < 0 {
			return base - 0.035*RoadHalfWidth + 0.18*shoulder
		}
		return base - 0.035*RoadHalfWidth - 0.12*shoulder
	case lateral < 0:
		d := -lateral - RoadHalfWidth - ShoulderWidth
		rough := 0.22*math.Sin(distance*0.61+d*1.43) + 0.13*math.Sin(distance*1.31-d*0.72)
		return base - 0.035*RoadHalfWidth + 0.15 + 0.82*d + 0.017*d*d + rough*smoothstep(d/1.5)
	default:
		d := lateral - RoadHalfWidth - ShoulderWidth
		rough := 0.18*math.Sin(distance*0.73-d*0.91) + 0.1*math.Sin(distance*1.17+d*0.6)
		return base - 0.035*RoadHalfWidth - 0.1 - 0.24*d - 0.028*d*d + rough*smoothstep(d/2.5)
	}
}

// SurfacePoint returns the full 3D point on that terrain, not merely a height.
func (t *Track) SurfacePoint(distance, lateral float64) Vec3 {
	pose := t.AtDistance(distance)
	p := pose.Position.Add(pose.Right.Mul(lateral))
	return V(p.X, t.TerrainAt(distance, lateral), p.Z)
}

// RoadPoint is used by the mesh builder for asphalt, markings and curbs.
func (t *Track) RoadPoint(distance, lateral float64) Vec3 {
	pose := t.AtDistance(distance)
	return V(
		pose.Position.X+pose.Right.X*lateral,
		pose.Position.Y-0.035*math.Abs(lateral),
		pose.Position.Z+pose.Right.Z*lateral,
	)
}
