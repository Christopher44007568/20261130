package color

import "math"

func mathPow(x, e float64) float64 { return math.Pow(x, e) }

func mathCbrt(x float64) float64 { return math.Cbrt(x) }

func mathSqrt(x float64) float64 { return math.Sqrt(x) }

// Median returns the median of a copied, sorted slice.
func Median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	cp := append([]float64(nil), xs...)
	// insertion-free stdlib sort.
	sortFloat64s(cp)
	n := len(cp)
	if n%2 == 1 {
		return cp[n/2]
	}
	return (cp[n/2-1] + cp[n/2]) / 2
}

// Mean returns the arithmetic mean.
func Mean(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	sum := 0.0
	for _, x := range xs {
		sum += x
	}
	return sum / float64(len(xs))
}
