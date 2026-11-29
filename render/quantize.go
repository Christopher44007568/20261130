package render

import (
	"image/color"
	"sort"
)

type rgbCube struct {
	pixels [][3]uint8
}

// QuantizeImage reduces the distinct colors of src to at most 256 entries.
func QuantizeImage(src [][3]uint8) color.Palette {
	cube := rgbCube{}
	for _, px := range src {
		cube.pixels = append(cube.pixels, [3]uint8{px[0], px[1], px[2]})
	}
	cubes := medianCut([]rgbCube{cube}, 256)

	pal := make(color.Palette, 0, len(cubes))
	for _, cb := range cubes {
		if len(cb.pixels) == 0 {
			continue
		}
		var r, g, b uint64
		for _, px := range cb.pixels {
			r += uint64(px[0])
			g += uint64(px[1])
			b += uint64(px[2])
		}
		n := uint64(len(cb.pixels))
		pal = append(pal, color.RGBA{
			R: uint8(r / n), G: uint8(g / n), B: uint8(b / n), A: 255,
		})
	}
	return pal
}

func medianCut(cubes []rgbCube, maxColors int) []rgbCube {
	for len(cubes) < maxColors {
		idx := -1
		maxRange := 0
		for i, cb := range cubes {
			if len(cb.pixels) < 2 {
				continue
			}
			if r := cubeRange(cb); r > maxRange {
				maxRange, idx = r, i
			}
		}
		if idx < 0 {
			break
		}
		target := cubes[idx]
		splitA, splitB := splitCube(target)
		cubes = append(append(cubes[:idx], splitA),
			append([]rgbCube{splitB}, cubes[idx+1:]...)...)
	}
	return cubes
}

func cubeRange(cb rgbCube) int {
	var minV [3]uint8
	var maxV [3]uint8
	minV[0], minV[1], minV[2] = 255, 255, 255
	for _, px := range cb.pixels {
		for k := 0; k < 3; k++ {
			if px[k] < minV[k] {
				minV[k] = px[k]
			}
			if px[k] > maxV[k] {
				maxV[k] = px[k]
			}
		}
	}
	best := 0
	for k := 1; k < 3; k++ {
		if int(maxV[k])-int(minV[k]) > int(maxV[best])-int(minV[best]) {
			best = k
		}
	}
	return int(maxV[best]) - int(minV[best])
}

func splitCube(cb rgbCube) (rgbCube, rgbCube) {
	axis := 0
	var minV, maxV [3]uint8
	minV[0], minV[1], minV[2] = 255, 255, 255
	for _, px := range cb.pixels {
		for k := 0; k < 3; k++ {
			if px[k] < minV[k] {
				minV[k] = px[k]
			}
			if px[k] > maxV[k] {
				maxV[k] = px[k]
			}
		}
	}
	for k := 1; k < 3; k++ {
		if int(maxV[k])-int(minV[k]) > int(maxV[axis])-int(minV[axis]) {
			axis = k
		}
	}
	sort.Slice(cb.pixels, func(i, j int) bool {
		return cb.pixels[i][axis] < cb.pixels[j][axis]
	})
	mid := len(cb.pixels) / 2
	return rgbCube{pixels: cb.pixels[:mid]}, rgbCube{pixels: cb.pixels[mid:]}
}
