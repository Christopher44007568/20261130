package main

import "math"

// Segment is a channel reach between a source/confluence and the next
// downstream confluence or outlet. Cells run upstream -> downstream.
type Segment struct {
	ID    int
	Cells [][2]int
	Order int // Strahler stream order
	Down  int // downstream segment id, -1 at the basin outlet
	Ups   []int
}

// Network is the full channel topology extracted from a DEM.
type Network struct {
	W, H  int
	Segs  []*Segment
	segAt []int // cell index -> segment id, -1 off-channel
	acc   []float64
}

// OutletAcc is the accumulated upstream area (in cells) at the segment mouth.
func (n *Network) OutletAcc(s *Segment) float64 {
	last := s.Cells[len(s.Cells)-1]
	return n.acc[last[1]*n.W+last[0]]
}

// Width returns the water-surface half width in cells for a segment.
// It scales with discharge (accumulated area) and a seasonal multiplier;
// it never touches topology, so seasonal changes cannot alter the channel.
func (n *Network) Width(s *Segment, season float64) float64 {
	w := (0.8 + math.Log2(1+n.OutletAcc(s))*0.45) * season
	if w < 0.5 {
		w = 0.5
	}
	if w > 3.5 {
		w = 3.5
	}
	return w
}

// ExtractNetwork builds the channel topology from flow direction and
// accumulation grids. Cells with acc >= threshold become river cells.
func ExtractNetwork(dir []int8, acc []float64, w, h int, threshold float64) *Network {
	n := &Network{W: w, H: h, acc: acc}
	n.segAt = make([]int, w*h)
	for i := range n.segAt {
		n.segAt[i] = -1
	}
	isRiver := func(i int) bool { return acc[i] >= threshold }

	// Count upstream river neighbors per cell.
	ups := make([]int, w*h)
	for i := 0; i < w*h; i++ {
		if !isRiver(i) || dir[i] < 0 {
			continue
		}
		j := (i/w+dirDY[dir[i]])*w + i%w + dirDX[dir[i]]
		if isRiver(j) {
			ups[j]++
		}
	}

	downstream := func(i int) int {
		d := dir[i]
		if d < 0 {
			return -1
		}
		j := (i/w+dirDY[d])*w + i%w + dirDX[d]
		if !isRiver(j) {
			return -1
		}
		return j
	}

	// A segment starts at a source (no river upstream) or at a confluence
	// cell (2+ river upstreams); it ends just before the next confluence.
	for start := 0; start < w*h; start++ {
		if !isRiver(start) || n.segAt[start] >= 0 {
			continue
		}
		if ups[start] == 1 {
			continue // mid-reach cell; its headwater walk will claim it
		}
		seg := &Segment{ID: len(n.Segs), Down: -1}
		cur := start
		for {
			seg.Cells = append(seg.Cells, [2]int{cur % w, cur / w})
			n.segAt[cur] = seg.ID
			nxt := downstream(cur)
			if nxt < 0 || ups[nxt] >= 2 {
				break
			}
			cur = nxt
		}
		n.Segs = append(n.Segs, seg)
	}

	// Link segments into a tree.
	for _, s := range n.Segs {
		last := s.Cells[len(s.Cells)-1]
		j := downstream(last[1]*w + last[0])
		if j < 0 {
			continue
		}
		s.Down = n.segAt[j]
		n.Segs[s.Down].Ups = append(n.Segs[s.Down].Ups, s.ID)
	}
	n.ComputeOrders()
	return n
}

// ComputeOrders assigns Strahler stream orders: leaves are 1, a confluence of
// two or more equal-max-order tributaries increments the order.
func (n *Network) ComputeOrders() {
	memo := make([]int, len(n.Segs))
	var solve func(id int) int
	solve = func(id int) int {
		if memo[id] != 0 {
			return memo[id]
		}
		s := n.Segs[id]
		if len(s.Ups) == 0 {
			memo[id] = 1
			return 1
		}
		max, cnt := 0, 0
		for _, u := range s.Ups {
			o := solve(u)
			if o > max {
				max, cnt = o, 1
			} else if o == max {
				cnt++
			}
		}
		if cnt >= 2 {
			max++
		}
		memo[id] = max
		return max
	}
	for _, s := range n.Segs {
		s.Order = solve(s.ID)
	}
}
