package main

// rng 是每条渲染路径独立持有的 PCG 随机数生成器，
// 无锁、可确定性复现，不依赖任何外部库。
type rng struct {
	state uint64
	inc   uint64
}

func newRNG(seq uint64) *rng {
	r := &rng{state: 0, inc: seq*2 + 1}
	r.Uint32()
	r.state += 0x853c49e6748fea9b
	r.Uint32()
	return r
}

// Uint32 返回 [0, 2^32) 内的伪随机整数（PCG-XSH-RR）。
func (r *rng) Uint32() uint32 {
	old := r.state
	r.state = old*6364136223846793005 + r.inc
	xorshifted := uint32(((old >> 18) ^ old) >> 27)
	rot := uint32(old >> 59)
	return (xorshifted >> rot) | (xorshifted << ((-rot) & 31))
}

// Float 返回 [0, 1) 内的均匀随机数。
func (r *rng) Float() float64 {
	return float64(r.Uint32()) / float64(1<<32)
}

// Range 返回 [lo, hi) 内的均匀随机数。
func (r *rng) Range(lo, hi float64) float64 {
	return lo + (hi-lo)*r.Float()
}
