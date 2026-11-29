package main

import (
	"math"
	"sync"
)

var roughnessLevels = []float64{0, 0.20, 0.42, 0.66, 0.92}

func cloneEnv(src *envMap) *envMap {
	dst := newEnvMap(src.width, src.height)
	copy(dst.pixels, src.pixels)
	return dst
}

// prefilterEnvironment applies a spherical, energy-normalized Gaussian lobe.
// The lat-long image is blurred horizontally with a per-row footprint that
// compensates for convergence at the poles, then blurred vertically. Three
// box passes approximate a Gaussian with linear time complexity.
func prefilterEnvironment(src *envMap, roughness float64) *envMap {
	if roughness <= 0.0001 {
		return cloneEnv(src)
	}
	sigma := 0.72 * math.Pow(roughness, 1.6)
	horizontal := blurHorizontalSpherical(src, sigma)
	return blurVerticalSpherical(horizontal, sigma)
}

func blurHorizontalSpherical(src *envMap, sigmaRadians float64) *envMap {
	dst := newEnvMap(src.width, src.height)
	dlon := 2 * math.Pi / float64(src.width)
	row := make([]rgb, src.width)
	temp := make([]rgb, src.width)
	for y := 0; y < src.height; y++ {
		lat := (0.5 - (float64(y)+0.5)/float64(src.height)) * math.Pi
		cosLat := math.Max(0.16, math.Abs(math.Cos(lat)))
		radius := int(math.Round(sigmaRadians / (dlon * cosLat)))
		radius = int(clamp(float64(radius), 0, float64(src.width/2)))
		copy(row, src.pixels[y*src.width:(y+1)*src.width])
		for pass := 0; pass < 3 && radius > 0; pass++ {
			boxBlurRowInto(temp, row, radius)
			row, temp = temp, row
		}
		copy(dst.pixels[y*src.width:(y+1)*src.width], row)
	}
	return dst
}

func blurVerticalSpherical(src *envMap, sigmaRadians float64) *envMap {
	dst := newEnvMap(src.width, src.height)
	dlat := math.Pi / float64(src.height)
	radius := int(math.Round(sigmaRadians / dlat))
	radius = int(clamp(float64(radius), 0, float64(src.height/2)))
	rows := make(chan int, src.height)
	var wg sync.WaitGroup
	workers := 8
	if src.width < 64 {
		workers = 2
	}
	wg.Add(workers)
	for worker := 0; worker < workers; worker++ {
		go func() {
			defer wg.Done()
			column := make([]rgb, src.height)
			temp := make([]rgb, src.height)
			for x := range rows {
				for y := 0; y < src.height; y++ {
					column[y] = src.pixels[y*src.width+x]
				}
				for pass := 0; pass < 3 && radius > 0; pass++ {
					boxBlurColumnInto(temp, column, radius)
					column, temp = temp, column
				}
				for y := 0; y < src.height; y++ {
					dst.pixels[y*src.width+x] = column[y]
				}
			}
		}()
	}
	for x := 0; x < src.width; x++ {
		rows <- x
	}
	close(rows)
	wg.Wait()
	return dst
}

func boxBlurRowInto(dst, src []rgb, radius int) {
	width := len(src)
	if radius <= 0 {
		copy(dst, src)
		return
	}
	var sum rgb
	for offset := -radius; offset <= radius; offset++ {
		sum = addRGB(sum, src[wrapIndex(offset, width)])
	}
	scale := 1 / float64(radius*2+1)
	for x := 0; x < width; x++ {
		dst[x] = scaleRGB(sum, scale)
		sum = subRGB(sum, src[wrapIndex(x-radius, width)])
		sum = addRGB(sum, src[wrapIndex(x+radius+1, width)])
	}
}

func boxBlurColumnInto(dst, src []rgb, radius int) {
	height := len(src)
	if radius <= 0 {
		copy(dst, src)
		return
	}
	var sum rgb
	for offset := -radius; offset <= radius; offset++ {
		sum = addRGB(sum, src[clampIndex(offset, height)])
	}
	scale := 1 / float64(radius*2+1)
	for y := 0; y < height; y++ {
		dst[y] = scaleRGB(sum, scale)
		sum = subRGB(sum, src[clampIndex(y-radius, height)])
		sum = addRGB(sum, src[clampIndex(y+radius+1, height)])
	}
}

func wrapIndex(index, size int) int {
	return ((index % size) + size) % size
}

func clampIndex(index, size int) int {
	if index < 0 {
		return 0
	}
	if index >= size {
		return size - 1
	}
	return index
}

func buildRoughnessChain(src *envMap) []*envMap {
	chain := make([]*envMap, len(roughnessLevels))
	var wg sync.WaitGroup
	wg.Add(len(roughnessLevels))
	for i, roughness := range roughnessLevels {
		go func(i int, roughness float64) {
			defer wg.Done()
			chain[i] = prefilterEnvironment(src, roughness)
		}(i, roughness)
	}
	wg.Wait()
	return chain
}
