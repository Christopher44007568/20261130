package layout

import (
	"math"

	"roomcheck/internal/geom"
)

// LeafOBB returns the door leaf rectangle at an opening angle in degrees.
// The leaf local X axis points from the hinge toward the free edge; its
// thickness is offset toward the opening side so the closed leaf stays inside
// the wall opening rather than straddling the outer face.
func (d Door) LeafOBB(angleDeg float64) geom.OBB {
	rad := geom.RadSigned(angleDeg)
	dir := geom.V(math.Cos(rad), math.Sin(rad))
	return geom.OBB{
		Center: d.Hinge.Add(dir.Scale(d.Width / 2)),
		Half:   geom.V(d.Width/2, d.Thickness/2),
		Rot:    rad,
	}
}

// CenterlineOBB returns a near-zero-thickness leaf on the hinge centreline.
// Inside-room swing checks use this so an embedded door frame is not mistaken
// for swinging through the outer wall.
func (d Door) CenterlineOBB(angleDeg float64) geom.OBB {
	rad := geom.RadSigned(angleDeg)
	dir := geom.V(math.Cos(rad), math.Sin(rad))
	return geom.OBB{
		Center: d.Hinge.Add(dir.Scale(d.Width / 2)),
		Half:   geom.V(d.Width/2, geom.Eps),
		Rot:    rad,
	}
}

// LeafAtOpen is a convenience for the fully open leaf.
func (d Door) LeafAtOpen() geom.OBB { return d.LeafOBB(d.OpenAngle) }

// LeafAtClosed is a convenience for the closed leaf.
func (d Door) LeafAtClosed() geom.OBB { return d.LeafOBB(d.ClosedAngle) }

// SwingCounterClockwise reports the configured sweep direction. A missing
// field defaults to counter-clockwise.
func (d Door) SwingCounterClockwise() bool {
	return d.SwingCCW == nil || *d.SwingCCW
}

// SweepAngles returns ordered absolute angles in degrees so the leaf moves
// counter-clockwise from From to To. To may exceed 360; callers normalise
// individual samples before evaluating LeafOBB.
func (d Door) SweepAngles() (from, to float64) {
	a0 := geom.NormAngleDeg(d.ClosedAngle)
	a1 := geom.NormAngleDeg(d.OpenAngle)
	mag := math.Abs(a1 - a0)
	if mag > 180+geom.Eps {
		mag = 360 - mag
	}
	if d.SwingCounterClockwise() {
		return a0, a0 + mag
	}
	return a0, a0 - mag
}

// SweepSector returns the zero-thickness wedge swept by the leaf centreline.
func (d Door) SweepSector() geom.Sector {
	from, to := d.SweepAngles()
	if to < from {
		return geom.NewSector(d.Hinge, d.Width, to, from)
	}
	return geom.NewSector(d.Hinge, d.Width, from, to)
}

// TargetAngle is the angle that must be reachable for the door to pass:
// Required when specified, otherwise the fully open angle.
func (d Door) TargetAngle() float64 {
	_, to := d.SweepAngles()
	if d.Required <= 0 {
		return to
	}
	from, _ := d.SweepAngles()
	if d.SwingCounterClockwise() {
		return from + d.Required
	}
	return from - d.Required
}

// LeafZSpan returns the vertical interval occupied by the leaf.
func (d Door) LeafZSpan() geom.ZSpan {
	return geom.ZSpan{Min: 0, Max: d.Height}
}
