package cloud

import (
	"math"

	"regtool/internal/geom"
)

// HashGrid is a uniform spatial hash supporting fixed-radius neighbor
// queries. It is used for local point-density / roughness statistics.
type HashGrid struct {
	cell  float64
	keys  map[[3]int][]int
	cloud *PointCloud
}

// NewHashGrid builds the index with cell size h (h > 0).
func NewHashGrid(c *PointCloud, h float64) *HashGrid {
	g := &HashGrid{cell: h, keys: make(map[[3]int][]int), cloud: c}
	for i, p := range c.Points {
		k := g.cellOf(p.Pos)
		g.keys[k] = append(g.keys[k], i)
	}
	return g
}

func (g *HashGrid) cellOf(p geom.Vec3) [3]int {
	return [3]int{
		int(math.Floor(p.X / g.cell)),
		int(math.Floor(p.Y / g.cell)),
		int(math.Floor(p.Z / g.cell)),
	}
}

// Neighbors returns indices of points within radius r of q. The result may
// include the query point itself when it belongs to the indexed cloud.
func (g *HashGrid) Neighbors(q geom.Vec3, r float64) []int {
	r2 := r * r
	lo := g.cellOf(geom.Vec3{X: q.X - r, Y: q.Y - r, Z: q.Z - r})
	hi := g.cellOf(geom.Vec3{X: q.X + r, Y: q.Y + r, Z: q.Z + r})
	var out []int
	for ix := lo[0]; ix <= hi[0]; ix++ {
		for iy := lo[1]; iy <= hi[1]; iy++ {
			for iz := lo[2]; iz <= hi[2]; iz++ {
				for _, idx := range g.keys[[3]int{ix, iy, iz}] {
					if g.pos(idx).Sub(q).Norm2() <= r2 {
						out = append(out, idx)
					}
				}
			}
		}
	}
	return out
}

// pos is stored indirectly so the grid stays allocation-light; callers
// supply the cloud through the package-level helper below.
var indexedCloud *PointCloud

func (g *HashGrid) pos(i int) geom.Vec3 { return g.cloud.Points[i].Pos }
