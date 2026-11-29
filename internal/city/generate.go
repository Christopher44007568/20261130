package city

import (
	"fmt"
	"math"
	"math/rand"
)

const (
	columnCount = 9
	rowCount    = 9
	blockPitch  = 29.0
	blockSize   = 22.0
)

type blockPlan struct {
	row, col int
	kind     string
}

func Generate() Model {
	rng := rand.New(rand.NewSource(20261130))
	cfg := DefaultCleanConfig()
	blocks := make([]Block, 0, columnCount*rowCount)
	raw := make([]RawBuilding, 0, 240)

	parks := map[[2]int]bool{
		{4, 4}: true,
		{1, 6}: true,
		{7, 2}: true,
		{6, 7}: true,
	}

	for row := 0; row < rowCount; row++ {
		for col := 0; col < columnCount; col++ {
			cx := float64(col-(columnCount-1)/2) * blockPitch
			cz := float64(row-(rowCount-1)/2) * blockPitch
			plan := blockPlan{row: row, col: col, kind: "urban"}
			if parks[[2]int{row, col}] {
				plan.kind = "park"
				if row == 4 && col == 4 {
					plan.kind = "plaza"
				}
			}
			block := Block{
				ID:        fmt.Sprintf("B-%d%d", row, col),
				Column:    col,
				Row:       row,
				Center:    Vec2{X: cx, Z: cz},
				Size:      blockSize,
				Kind:      plan.kind,
				Buildings: []string{},
			}
			if plan.kind == "urban" {
				buildings := planBlock(rng, block, col, row)
				for i := range buildings {
					buildings[i].ID = fmt.Sprintf("%s-%02d", block.ID, i+1)
					buildings[i].BlockID = block.ID
					block.Buildings = append(block.Buildings, buildings[i].ID)
					raw = append(raw, buildings[i])
				}
			}
			blocks = append(blocks, block)
		}
	}

	injectAnomalies(raw)
	clean, stats := CleanBuildings(raw, cfg)
	stats.Blocks = len(blocks)

	return Model{
		Name:        "Northbank",
		District:    "Sector 04",
		Units:       "metres",
		ColumnCount: columnCount,
		RowCount:    rowCount,
		BlockPitch:  blockPitch,
		StreetWidth: blockPitch - blockSize,
		Blocks:      blocks,
		Buildings:   clean,
		Stats:       stats,
		LODPolicy: LODPolicy{
			HighRatio:   cfg.HighRatio,
			MediumRatio: cfg.MediumRatio,
			Hysteresis:  cfg.Hysteresis,
		},
	}
}

func planBlock(rng *rand.Rand, block Block, col, row int) []RawBuilding {
	inset := 2.1
	minX := block.Center.X - blockSize/2 + inset
	maxX := block.Center.X + blockSize/2 - inset
	minZ := block.Center.Z - blockSize/2 + inset
	maxZ := block.Center.Z + blockSize/2 - inset
	availableX := maxX - minX
	availableZ := maxZ - minZ
	out := make([]RawBuilding, 0, 3)

	layout := rng.Intn(100)
	switch {
	case layout < 22:
		w := availableX * (0.68 + rng.Float64()*0.24)
		d := availableZ * (0.62 + rng.Float64()*0.3)
		height := buildingHeight(rng, block.Center, 1)
		shapeW, shapeD := w, d
		out = append(out, RawBuilding{
			Footprint: footprintRect(block.Center.X, block.Center.Z, shapeW, shapeD, height, rng),
			RawHeight: height,
			Style:     roofStyle(rng, height),
		})
	case layout < 63:
		vertical := rng.Intn(2) == 0
		if vertical {
			depth := availableZ * (0.72 + rng.Float64()*0.22)
			w1 := availableX*0.46 - 0.5
			w2 := availableX*0.46 - 0.4
			x1 := block.Center.X - availableX*0.25
			x2 := block.Center.X + availableX*0.25
			h1 := buildingHeight(rng, Vec2{X: x1, Z: block.Center.Z}, 2)
			h2 := buildingHeight(rng, Vec2{X: x2, Z: block.Center.Z}, 3)
			out = append(out,
				RawBuilding{Footprint: footprintRect(x1, block.Center.Z, w1, depth, h1, rng), RawHeight: h1, Style: roofStyle(rng, h1)},
				RawBuilding{Footprint: footprintRect(x2, block.Center.Z, w2, depth*0.92, h2, rng), RawHeight: h2, Style: roofStyle(rng, h2)},
			)
		} else {
			w := availableX * (0.76 + rng.Float64()*0.2)
			d1 := availableZ*0.46 - 0.5
			d2 := availableZ*0.46 - 0.3
			z1 := block.Center.Z - availableZ*0.25
			z2 := block.Center.Z + availableZ*0.25
			h1 := buildingHeight(rng, Vec2{X: block.Center.X, Z: z1}, 2)
			h2 := buildingHeight(rng, Vec2{X: block.Center.X, Z: z2}, 3)
			out = append(out,
				RawBuilding{Footprint: footprintRect(block.Center.X, z1, w, d1, h1, rng), RawHeight: h1, Style: roofStyle(rng, h1)},
				RawBuilding{Footprint: footprintRect(block.Center.X, z2, w*0.93, d2, h2, rng), RawHeight: h2, Style: roofStyle(rng, h2)},
			)
		}
	default:
		width := availableX/3 - 0.55
		for i := 0; i < 3; i++ {
			x := minX + width/2 + float64(i)*(width+0.8)
			d := availableZ * (0.62 + rng.Float64()*0.3)
			height := buildingHeight(rng, Vec2{X: x, Z: block.Center.Z}, i+1)
			out = append(out, RawBuilding{
				Footprint: footprintRect(x, block.Center.Z, width, d, height, rng),
				RawHeight: height,
				Style:     roofStyle(rng, height),
			})
		}
	}
	return out
}

func buildingHeight(rng *rand.Rand, at Vec2, salt int) float64 {
	coreDX := at.X - 15
	coreDZ := at.Z + 13
	coreDistance := math.Hypot(coreDX, coreDZ)
	core := math.Exp(-(coreDistance * coreDistance) / (2 * 62 * 62))
	height := 7.5 + rng.Float64()*12 + core*32
	if core > 0.52 && rng.Float64() < 0.38 {
		height += 24 + rng.Float64()*25
	}
	if rng.Float64() < 0.05 {
		height += 18 + rng.Float64()*20
	}
	height += float64(salt%3-1) * 1.7
	return round1(math.Max(6, height))
}

func roofStyle(rng *rand.Rand, height float64) string {
	if height >= 48 {
		if rng.Float64() < 0.46 {
			return "hip"
		}
		return "flat"
	}
	if height >= 22 {
		roll := rng.Intn(100)
		switch {
		case roll < 37:
			return "gable"
		case roll < 63:
			return "hip"
		default:
			return "flat"
		}
	}
	if rng.Float64() < 0.62 {
		return "gable"
	}
	return "flat"
}

func footprintRect(cx, cz, w, d, height float64, rng *rand.Rand) []Vec2 {
	minX, maxX := cx-w/2, cx+w/2
	minZ, maxZ := cz-d/2, cz+d/2
	if height > 28 && rng.Float64() < 0.42 {
		cut := math.Min(w, d) * 0.14
		return []Vec2{
			{X: minX + cut, Z: minZ},
			{X: maxX - cut, Z: minZ},
			{X: maxX, Z: minZ + cut},
			{X: maxX, Z: maxZ - cut},
			{X: maxX - cut, Z: maxZ},
			{X: minX + cut, Z: maxZ},
			{X: minX, Z: maxZ - cut},
			{X: minX, Z: minZ + cut},
		}
	}
	return []Vec2{
		{X: minX, Z: minZ},
		{X: maxX, Z: minZ},
		{X: maxX, Z: maxZ},
		{X: minX, Z: maxZ},
	}
}

func injectAnomalies(raw []RawBuilding) {
	injections := []struct {
		block string
		index int
		value float64
	}{
		{block: "B-52", index: 0, value: 780},
		{block: "B-66", index: 0, value: -24},
		{block: "B-23", index: 1, value: 0},
		{block: "B-45", index: 0, value: 265},
	}
	for _, item := range injections {
		for i := range raw {
			if raw[i].BlockID != item.block {
				continue
			}
			if item.index == 0 || raw[i].ID[len(raw[i].ID)-2:] == fmt.Sprintf("%02d", item.index+1) {
				raw[i].RawHeight = item.value
				if item.value >= 48 || item.value <= 0 {
					raw[i].Style = "hip"
				}
				break
			}
		}
	}
}
