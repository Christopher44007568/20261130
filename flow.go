package main

import (
	"container/heap"
	"math"
	"sort"
)

// D8 neighbor offsets, clockwise from east.
var dirDX = [8]int{1, 1, 0, -1, -1, -1, 0, 1}
var dirDY = [8]int{0, 1, 1, 1, 0, -1, -1, -1}
var dirDist = [8]float64{1, math.Sqrt2, 1, math.Sqrt2, 1, math.Sqrt2, 1, math.Sqrt2}

type cellItem struct {
	elev float64
	idx  int
}

type elevHeap []cellItem

func (p elevHeap) Len() int            { return len(p) }
func (p elevHeap) Less(i, j int) bool  { return p[i].elev < p[j].elev }
func (p elevHeap) Swap(i, j int)       { p[i], p[j] = p[j], p[i] }
func (p *elevHeap) Push(x interface{}) { *p = append(*p, x.(cellItem)) }
func (p *elevHeap) Pop() interface{} {
	old := *p
	n := len(old)
	it := old[n-1]
	*p = old[:n-1]
	return it
}

// PriorityFill returns a depressionless elevation surface: every cell is
// guaranteed to have a downhill path to the map border.
func PriorityFill(d *DEM) []float64 {
	w, h := d.W, d.H
	filled := make([]float64, w*h)
	done := make([]bool, w*h)
	pq := &elevHeap{}
	seed := func(i int) {
		filled[i] = d.Elev[i]
		done[i] = true
		heap.Push(pq, cellItem{d.Elev[i], i})
	}
	for x := 0; x < w; x++ {
		seed(x)
		seed((h-1)*w + x)
	}
	for y := 1; y < h-1; y++ {
		seed(y * w)
		seed(y*w + w - 1)
	}
	const eps = 1e-3
	for pq.Len() > 0 {
		it := heap.Pop(pq).(cellItem)
		cx, cy := it.idx%w, it.idx/w
		for k := 0; k < 8; k++ {
			nx, ny := cx+dirDX[k], cy+dirDY[k]
			if nx < 0 || ny < 0 || nx >= w || ny >= h {
				continue
			}
			ni := ny*w + nx
			if done[ni] {
				continue
			}
			done[ni] = true
			e := d.Elev[ni]
			if e < it.elev+eps {
				e = it.elev + eps
			}
			filled[ni] = e
			heap.Push(pq, cellItem{e, ni})
		}
	}
	return filled
}

// FlowDir computes the D8 steepest-descent direction per cell on the filled
// surface; -1 marks outlets with no lower neighbor.
func FlowDir(filled []float64, w, h int) []int8 {
	dir := make([]int8, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := y*w + x
			best := int8(-1)
			bestSlope := 0.0
			for k := 0; k < 8; k++ {
				nx, ny := x+dirDX[k], y+dirDY[k]
				if nx < 0 || ny < 0 || nx >= w || ny >= h {
					continue
				}
				s := (filled[i] - filled[ny*w+nx]) / dirDist[k]
				if s > bestSlope {
					bestSlope = s
					best = int8(k)
				}
			}
			dir[i] = best
		}
	}
	return dir
}

// FlowAccum accumulates upstream cell counts by processing cells from high to
// low filled elevation.
func FlowAccum(filled []float64, dir []int8, w, h int) []float64 {
	acc := make([]float64, w*h)
	for i := range acc {
		acc[i] = 1
	}
	order := make([]int, w*h)
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(a, b int) bool { return filled[order[a]] > filled[order[b]] })
	for _, i := range order {
		d := dir[i]
		if d < 0 {
			continue
		}
		j := (i/w+dirDY[d])*w + i%w + dirDX[d]
		acc[j] += acc[i]
	}
	return acc
}
