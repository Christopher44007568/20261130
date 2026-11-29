package main

// Deterministic pseudo-random source so every run reproduces the same
// fragment, damage pattern and report. No third-party dependencies.
type rng struct {
	state uint64
}

func newRNG(seed uint64) *rng {
	if seed == 0 {
		seed = 0x9e3779b97f4a7c15
	}
	return &rng{state: seed}
}

// next returns a uniformly distributed uint64 (xorshift64*).
func (r *rng) next() uint64 {
	x := r.state
	x ^= x >> 12
	x ^= x << 25
	x ^= x >> 27
	r.state = x
	return x * 0x2545f4914f6cdd1d
}

// float returns a value in [0,1).
func (r *rng) float() float64 {
	return float64(r.next()>>11) / float64(uint64(1)<<53)
}

// rangeF returns a value in [lo,hi).
func (r *rng) rangeF(lo, hi float64) float64 {
	return lo + r.float()*(hi-lo)
}

// intN returns an integer in [0,n).
func (r *rng) intN(n int) int {
	if n <= 0 {
		return 0
	}
	return int(r.next() % uint64(n))
}
