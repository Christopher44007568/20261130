package route

import "math"

const (
	LaneOffset       = -1.05
	BodyWidth        = 1.96
	BodyLength       = 4.55
	WheelRadius      = 0.43
	Wheelbase        = 2.70
	WheelTrack       = 2.00
	BodyClearance    = 0.19
	WheelSuspension  = 0.12
	VehicleUnderside = 0.0
)

type Wheel struct {
	LocalX  float64
	LocalZ  float64
	Center  Vec3
	Contact Vec3
	Steer   float64
}

type Vehicle struct {
	State      State
	Base       Vec3
	Right      Vec3
	Up         Vec3
	Forward    Vec3
	Pitch      float64
	Roll       float64
	Yaw        float64
	Clearance  float64
	Wheels     [4]Wheel
	BodyPoints []Vec3
	HeadlightA Vec3
	HeadlightB Vec3
	TailLampA  Vec3
	TailLampB  Vec3
}

// Point maps a body-local coordinate to world space.
func (v Vehicle) Point(x, y, z float64) Vec3 {
	return v.Base.
		Add(v.Right.Mul(x)).
		Add(v.Up.Mul(y)).
		Add(v.Forward.Mul(z))
}

// PlaceVehicle resolves the car from the same time sample as the route
// cursor. Pitch and roll come from the wheel contact plane; the chassis is
// then lifted if any footprint probe would enter the cut slope.
func (t *Track) PlaceVehicle(state State) Vehicle {
	distance := state.Pose.Distance
	if distance < 0 {
		distance += t.total
	}
	pose := state.Pose
	pose.Distance = distance
	pose.Speed = state.Speed

	flatForward := V(pose.Forward.X, 0, pose.Forward.Z).Normalized()
	flatRight := V(pose.Right.X, 0, pose.Right.Z).Normalized()
	front := t.TerrainAt(distance+Wheelbase*0.5, LaneOffset)
	rear := t.TerrainAt(distance-Wheelbase*0.5, LaneOffset)
	right := t.TerrainAt(distance, LaneOffset+WheelTrack*0.5)
	left := t.TerrainAt(distance, LaneOffset-WheelTrack*0.5)

	pitch := math.Atan2(front-rear, Wheelbase)
	roll := math.Atan2(right-left, WheelTrack)
	forward := flatForward.Mul(math.Cos(pitch)).Add(V(0, 1, 0).Mul(math.Sin(pitch))).Normalized()
	bodyRight := flatRight.Mul(math.Cos(roll)).Add(V(0, 1, 0).Mul(math.Sin(roll)))
	bodyRight = bodyRight.Sub(forward.Mul(bodyRight.Dot(forward))).Normalized()
	up := forward.Cross(bodyRight).Normalized()

	center := pose.Position.Add(pose.Right.Mul(LaneOffset))
	anchorY := math.Inf(-1)
	for _, x := range []float64{-BodyWidth / 2, 0, BodyWidth / 2} {
		for _, z := range []float64{-BodyLength / 2, -BodyLength / 4, 0, BodyLength / 4, BodyLength / 2} {
			ground := t.TerrainAt(distance+z, LaneOffset+x)
			needed := ground + BodyClearance - (bodyRight.Y*x + forward.Y*z)
			anchorY = math.Max(anchorY, needed)
		}
	}

	vehicle := Vehicle{
		State:   state,
		Base:    V(center.X, anchorY, center.Z),
		Right:   bodyRight,
		Up:      up,
		Forward: forward,
		Pitch:   pitch,
		Roll:    roll,
		Yaw:     math.Atan2(pose.Forward.X, pose.Forward.Z),
	}

	wheels := [][3]float64{
		{-WheelTrack / 2, 1, -Wheelbase / 2},
		{WheelTrack / 2, 1, -Wheelbase / 2},
		{-WheelTrack / 2, 1, Wheelbase / 2},
		{WheelTrack / 2, 1, Wheelbase / 2},
	}
	for i, spec := range wheels {
		steer := 0.0
		if spec[2] > 0 {
			steer = clamp(pose.Curvature*2.2, -0.52, 0.52)
		}
		contact := t.SurfacePoint(distance+spec[2], LaneOffset+spec[0])
		vehicle.Wheels[i] = Wheel{
			LocalX:  spec[0],
			LocalZ:  spec[2],
			Contact: contact,
			Center:  contact.Add(V(0, WheelRadius, 0)),
			Steer:   steer,
		}
	}

	vehicle.Clearance = math.Inf(1)
	for _, x := range []float64{-BodyWidth / 2, 0, BodyWidth / 2} {
		for _, z := range []float64{-BodyLength / 2, -BodyLength / 4, 0, BodyLength / 4, BodyLength / 2} {
			p := vehicle.Point(x, VehicleUnderside, z)
			ground := t.TerrainAt(distance+z, LaneOffset+x)
			vehicle.Clearance = math.Min(vehicle.Clearance, p.Y-ground)
		}
	}
	if math.IsInf(vehicle.Clearance, 0) {
		vehicle.Clearance = 0
	}

	vehicle.HeadlightA = vehicle.Point(-0.57, 0.66, BodyLength/2+0.02)
	vehicle.HeadlightB = vehicle.Point(0.57, 0.66, BodyLength/2+0.02)
	vehicle.TailLampA = vehicle.Point(-0.66, 0.72, -BodyLength/2-0.02)
	vehicle.TailLampB = vehicle.Point(0.66, 0.72, -BodyLength/2-0.02)
	vehicle.BodyPoints = vehicle.footprint()
	return vehicle
}

func (v Vehicle) footprint() []Vec3 {
	return []Vec3{
		v.Point(-BodyWidth/2, 0, -BodyLength/2),
		v.Point(BodyWidth/2, 0, -BodyLength/2),
		v.Point(BodyWidth/2, 0, BodyLength/2),
		v.Point(-BodyWidth/2, 0, BodyLength/2),
	}
}
