package terrain

import (
	"math"

	"terrainrelief/internal/mathutil"
)

func CanyonCenter(nz float64) float64 {
	return -0.035 +
		0.058*math.Sin(4.35*nz+0.24) +
		0.017*math.Sin(9.2*nz+1.41) +
		0.008*math.Sin(15.0*nz-0.6)
}

func gauss(v, center, sigma float64) float64 {
	d := (v - center) / sigma
	return math.Exp(-0.5 * d * d)
}

// ElevationAt returns physical elevation in metres. The canyon is cut through
// the central saddle after the two massifs are combined, which gives the
// renderer one continuous surface instead of two overlapping height patches.
func ElevationAt(x, z float64) float64 {
	nx, nz := Normalized(x, z)
	r := math.Hypot(nx, nz)
	d := CoastRadius(math.Atan2(nz, nx)) - r
	land := LandnessAt(x, z)
	if land == 0 {
		return -58 + 4*mathutil.FBM(x/2100+3.2, z/2100-1.7, 3)
	}

	shore := mathutil.Smoothstep(0, 0.115, d)
	west := 1510 * gauss(nx, -0.315, 0.205) * gauss(nz, 0.045, 0.325)
	east := 1260 * gauss(nx, 0.275, 0.225) * gauss(nz, -0.045, 0.345)
	saddle := 470 * gauss(nx, -0.015, 0.30) * gauss(nz, 0.02, 0.20)
	shoulder := 230 * gauss(nx, -0.65, 0.18) * gauss(nz, -0.28, 0.25)
	mass := west + east + saddle + shoulder
	relief := mathutil.RidgeNoise(nx*6.2+3.4, nz*7.1-1.8, 3)
	mass += (relief - 0.38) * 260 * mathutil.Smoothstep(250, 850, mass)

	cx := CanyonCenter(nz)
	dx := nx - cx
	canyonMask := mathutil.Smoothstep(170, 640, mass)
	canyon := 790 * math.Exp(-0.5*math.Pow(dx/0.052, 2)) * canyonMask
	valleyFloor := 80 * math.Exp(-0.5*math.Pow(dx/0.12, 2))

	rough := 104 * (mathutil.FBM(x/1250+4.7, z/1250-2.9, 4) - 0.5)
	ridges := 74 * (mathutil.RidgeNoise(x/2100-1.4, z/2100+3.1, 3) - 0.42)
	fine := 21 * (mathutil.FBM(x/310+8.1, z/310+1.3, 3) - 0.5)
	base := 34 + 52*mathutil.FBM(x/3400+2.3, z/3400+7.1, 3)

	h := -58 + shore*(base+mass-canyon+valleyFloor+rough+ridges+fine)
	if land < 1 {
		sea := -58 + 3*mathutil.FBM(x/900+1.1, z/900+8.2, 2)
		h = mathutil.Lerp(sea, h, land)
	}
	return h
}

func slopeFromGradients(dx, dz, verticalScale float64) float64 {
	return math.Atan(math.Hypot(dx, dz) * verticalScale)
}

func surfaceNormal(dx, dz, verticalScale float64) (nx, ny, nz float64) {
	nx = -dx * verticalScale
	ny = 1
	nz = -dz * verticalScale
	l := math.Sqrt(nx*nx + ny*ny + nz*nz)
	return nx / l, ny / l, nz / l
}

func sceneHeight(x, z, verticalScale float64) float64 {
	return ElevationAt(x, z) * verticalScale
}
