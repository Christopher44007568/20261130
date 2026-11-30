package render

import (
	"fmt"
	"math"

	"roadtrace/internal/route"
)

type colorStop struct {
	at float64
	r  float64
	g  float64
	b  float64
}

var speedStops = []colorStop{
	{0.00, 38, 123, 255},
	{0.28, 44, 205, 190},
	{0.55, 164, 224, 97},
	{0.78, 255, 190, 73},
	{1.00, 255, 92, 88},
}

func speedColor(speed float64) string {
	t := (speed - route.MinSpeed) / (route.MaxSpeed - route.MinSpeed)
	t = math.Max(0, math.Min(1, t))
	for i := 1; i < len(speedStops); i++ {
		if t <= speedStops[i].at {
			a, b := speedStops[i-1], speedStops[i]
			f := (t - a.at) / (b.at - a.at)
			return fmt.Sprintf("#%02x%02x%02x",
				int(a.r+(b.r-a.r)*f),
				int(a.g+(b.g-a.g)*f),
				int(a.b+(b.b-a.b)*f))
		}
	}
	last := speedStops[len(speedStops)-1]
	return fmt.Sprintf("#%02x%02x%02x", int(last.r), int(last.g), int(last.b))
}

func speedBandColor(speed float64) string {
	return speedColor(speed)
}
