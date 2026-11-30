package render

import (
	"math"

	"roadtrace/internal/route"
)

func addVehicle(dst []polygon, car route.Vehicle) []polygon {
	accent := speedColor(car.State.Speed)
	shadow := make([]route.Vec3, 0, 4)
	for _, p := range car.BodyPoints {
		shadow = append(shadow, p.Sub(route.V(0, 0.025, 0)))
	}
	dst = append(dst, polygon{points: shadow, fill: "#030708", opacity: .34, bias: .08})

	body := boxStyle{
		top: "#d99a3b", bottom: "#49331c", left: "#b97b2c",
		right: "#e0a94d", front: "#c98a36", back: "#8b5c24",
	}
	glass := boxStyle{
		top: "#8eb2b8", bottom: "#18282d", left: "#31525a",
		right: "#426b73", front: "#28464d", back: "#1d383f",
	}
	dark := boxStyle{
		top: "#4d5555", bottom: "#151a1b", left: "#272f30",
		right: "#343d3e", front: "#30393a", back: "#1c2324",
	}

	mainCenter := car.Point(0, 0.45, -0.02)
	dst = addBox(dst, mainCenter, car.Right, car.Up, car.Forward, 1.94, 0.50, 4.30, body)
	sillCenter := car.Point(0, 0.29, -0.03)
	dst = addBox(dst, sillCenter, car.Right, car.Up, car.Forward, 1.98, 0.15, 4.08, dark)
	dst = addBeam(dst, car.Point(-0.94, 0.28, -1.72), car.Point(-0.94, 0.28, 1.72), .025, car.Up, accent)
	dst = addBeam(dst, car.Point(0.94, 0.28, -1.72), car.Point(0.94, 0.28, 1.72), .025, car.Up, accent)

	hood := car.Point(0, 0.71, 1.28)
	dst = addBox(dst, hood, car.Right, car.Up, car.Forward, 1.84, 0.17, 1.48, body)
	cabin := car.Point(0, 1.01, -0.36)
	dst = addBox(dst, cabin, car.Right, car.Up, car.Forward, 1.70, 0.65, 2.05, glass)
	roof := car.Point(0, 1.365, -0.42)
	dst = addBox(dst, roof, car.Right, car.Up, car.Forward, 1.56, 0.09, 1.64, body)

	// A-pillars and the rear quarter give the glass volume a readable silhouette.
	dst = addBeam(dst, car.Point(-0.86, 0.69, 0.67), car.Point(-0.78, 1.35, 0.38), .075, car.Forward, "#d09238")
	dst = addBeam(dst, car.Point(0.86, 0.69, 0.67), car.Point(0.78, 1.35, 0.38), .075, car.Forward, "#d09238")
	dst = addBeam(dst, car.Point(-0.83, 0.70, -1.33), car.Point(-0.77, 1.33, -1.21), .08, car.Forward, "#c38630")
	dst = addBeam(dst, car.Point(0.83, 0.70, -1.33), car.Point(0.77, 1.33, -1.21), .08, car.Forward, "#c38630")

	dst = addBox(dst, car.Point(0, 0.50, 2.18), car.Right, car.Up, car.Forward, 1.88, 0.20, 0.12, dark)
	dst = addBox(dst, car.Point(0, 0.46, -2.15), car.Right, car.Up, car.Forward, 1.86, 0.22, 0.12, dark)
	dst = addBox(dst, car.Point(0, 0.82, -2.02), car.Right, car.Up, car.Forward, 1.46, 0.09, 0.08, body)

	dst = addBox(dst, car.Point(-0.58, 0.71, 2.24), car.Right, car.Up, car.Forward, 0.40, 0.13, 0.04, boxStyle{
		top: "#fff2c4", bottom: "#7c6f46", left: "#fbe6a8", right: "#fff8dc", front: "#fff6d4", back: "#776b47",
	})
	dst = addBox(dst, car.Point(0.58, 0.71, 2.24), car.Right, car.Up, car.Forward, 0.40, 0.13, 0.04, boxStyle{
		top: "#fff2c4", bottom: "#7c6f46", left: "#fbe6a8", right: "#fff8dc", front: "#fff6d4", back: "#776b47",
	})
	tail := boxStyle{
		top: "#ff8a73", bottom: "#5b1817", left: "#d4483c",
		right: "#ff7964", front: "#ff6258", back: "#7c2923",
	}
	dst = addBox(dst, car.Point(-0.67, 0.73, -2.23), car.Right, car.Up, car.Forward, 0.36, 0.12, 0.04, tail)
	dst = addBox(dst, car.Point(0.67, 0.73, -2.23), car.Right, car.Up, car.Forward, 0.36, 0.12, 0.04, tail)
	dst = addBox(dst, car.Point(0, 0.43, -2.23), car.Right, car.Up, car.Forward, 0.48, 0.11, 0.04, dark)

	for _, wheel := range car.Wheels {
		dst = addWheel(dst, car, wheel)
		dst = addBeam(dst, wheel.Center, car.Point(wheel.LocalX*0.86, 0.39, wheel.LocalZ), .035, car.Right, "#232c2e")
	}
	return dst
}

func addWheel(dst []polygon, car route.Vehicle, wheel route.Wheel) []polygon {
	const segments = 12
	axis := car.Right.Mul(math.Cos(wheel.Steer)).Add(car.Forward.Mul(math.Sin(wheel.Steer))).Normalized()
	roll := car.Forward.Mul(math.Cos(wheel.Steer)).Sub(car.Right.Mul(math.Sin(wheel.Steer))).Normalized()
	up := car.Up
	outer := wheel.Center.Add(axis.Mul(0.17))
	inner := wheel.Center.Sub(axis.Mul(0.17))
	outerRing := make([]route.Vec3, 0, segments)
	innerRing := make([]route.Vec3, 0, segments)
	for i := 0; i < segments; i++ {
		a := 2 * math.Pi * float64(i) / segments
		radial := up.Mul(math.Cos(a)).Add(roll.Mul(math.Sin(a))).Mul(route.WheelRadius)
		outerRing = append(outerRing, outer.Add(radial))
		innerRing = append(innerRing, inner.Add(radial))
	}
	for i := 0; i < segments; i++ {
		j := (i + 1) % segments
		fill := "#15191a"
		if i%2 == 0 {
			fill = "#1c2223"
		}
		dst = append(dst, polygon{
			points: []route.Vec3{innerRing[i], innerRing[j], outerRing[j], outerRing[i]},
			fill:   fill,
		})
	}
	dst = append(dst, polygon{points: outerRing, fill: "#262d2e", stroke: "#0c1011", width: .7})
	hub := make([]route.Vec3, 0, segments)
	for i := 0; i < segments; i++ {
		a := 2 * math.Pi * float64(i) / segments
		radial := up.Mul(math.Cos(a)).Add(roll.Mul(math.Sin(a))).Mul(route.WheelRadius * .48)
		hub = append(hub, outer.Add(axis.Mul(.012)).Add(radial))
	}
	dst = append(dst, polygon{points: hub, fill: "#747b78", stroke: "#242a2a", width: .5})
	return dst
}
