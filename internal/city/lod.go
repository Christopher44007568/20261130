package city

import "math"

type Camera struct {
	X float64
	Y float64
	Z float64
}

// TierForBlock selects detail for an entire block from its distance to the
// camera, normalised by camera orbit distance. Tying the decision to blocks
// avoids a street corner showing three different roof treatments at once.
func TierForBlock(block Vec2, camera Camera, orbitDistance float64, policy LODPolicy) int {
	if orbitDistance <= 0 {
		return TierHigh
	}
	dx, dz := block.X-camera.X, block.Z-camera.Z
	ratio := math.Hypot(dx, dz) / orbitDistance
	switch {
	case ratio <= policy.HighRatio:
		return TierHigh
	case ratio <= policy.MediumRatio:
		return TierMedium
	default:
		return TierLow
	}
}

// StableTier adds hysteresis around the thresholds so a slow orbit does not
// repeatedly rebuild the whole scene on a boundary.
func StableTier(block Vec2, camera Camera, orbitDistance float64, policy LODPolicy, previous int) int {
	next := TierForBlock(block, camera, orbitDistance, policy)
	if next == previous || orbitDistance <= 0 {
		return next
	}
	dx, dz := block.X-camera.X, block.Z-camera.Z
	ratio := math.Hypot(dx, dz) / orbitDistance
	switch previous {
	case TierHigh:
		if ratio <= policy.HighRatio+policy.Hysteresis {
			return TierHigh
		}
	case TierMedium:
		if ratio >= policy.HighRatio-policy.Hysteresis && ratio <= policy.MediumRatio+policy.Hysteresis {
			return TierMedium
		}
	case TierLow:
		if ratio >= policy.MediumRatio-policy.Hysteresis {
			return TierLow
		}
	}
	return next
}
