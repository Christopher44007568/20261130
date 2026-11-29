package main

import "math"

type Volume struct {
	Width  int
	Height int
	Depth  int
	HU     []int16
	Metal  []bool
	Streak []bool
}

func (v Volume) index(x, y, z int) int {
	return (z*v.Height+y)*v.Width + x
}

func (v Volume) inside(x, y, z int) bool {
	return x >= 0 && x < v.Width && y >= 0 && y < v.Height && z >= 0 && z < v.Depth
}

func SyntheticVolume(width, height, depth int) Volume {
	volume := Volume{
		Width:  width,
		Height: height,
		Depth:  depth,
		HU:     make([]int16, width*height*depth),
		Metal:  make([]bool, width*height*depth),
		Streak: make([]bool, width*height*depth),
	}

	cx := float64(width-1) / 2
	cy := float64(height-1) / 2
	cz := float64(depth-1) / 2
	bodyRX := float64(width) * 0.42
	bodyRY := float64(height) * 0.34
	bodyRZ := float64(depth) * 0.43

	for z := 0; z < depth; z++ {
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				idx := volume.index(x, y, z)
				volume.HU[idx] = -1000

				dx := (float64(x) - cx) / bodyRX
				dy := (float64(y) - cy) / bodyRY
				dz := (float64(z) - cz) / bodyRZ
				body := dx*dx + dy*dy + dz*dz
				if body <= 1 {
					volume.HU[idx] = 40 + int16(18*math.Sin(float64(x)*0.21)+12*math.Cos(float64(y)*0.17))
				}

				lungX := ((float64(x) - cx) / (bodyRX * 0.58))
				lungY := ((float64(y) - cy) / (bodyRY * 0.62))
				lungZ := ((float64(z) - (cz - bodyRZ*0.08)) / (bodyRZ * 0.50))
				if lungX*lungX+lungY*lungY+lungZ*lungZ <= 1 {
					volume.HU[idx] = -680 + int16(35*math.Sin(float64(x+y)*0.31))
				}

				boneCenterX := cx + bodyRX*0.18
				boneCenterY := cy + bodyRY*0.08
				boneCenterZ := cz + bodyRZ*0.02
				boneDist := math.Pow((float64(x)-boneCenterX)/7.5, 2) +
					math.Pow((float64(y)-boneCenterY)/6.5, 2) +
					math.Pow((float64(z)-boneCenterZ)/9.5, 2)
				if boneDist <= 1 && volume.HU[idx] > -200 {
					volume.HU[idx] = 720
				}

				metalDist := math.Pow((float64(x)-(cx+bodyRX*0.34))/3.0, 2) +
					math.Pow((float64(y)-(cy+bodyRY*0.18))/3.0, 2) +
					math.Pow((float64(z)-(cz+bodyRZ*0.10))/4.0, 2)
				if metalDist <= 1 {
					volume.HU[idx] = 3000
					volume.Metal[idx] = true
				}
			}
		}
	}

	volume.addMetalStreaks(cx+bodyRX*0.34, cy+bodyRY*0.18, cz+bodyRZ*0.10)
	return volume
}

func (v Volume) addMetalStreaks(centerX, centerY, centerZ float64) {
	mx, my, mz := int(math.Round(centerX)), int(math.Round(centerY)), int(math.Round(centerZ))
	for z := 0; z < v.Depth; z++ {
		for y := 0; y < v.Height; y++ {
			for x := 0; x < v.Width; x++ {
				idx := v.index(x, y, z)
				if v.Metal[idx] || v.HU[idx] == -1000 {
					continue
				}
				aligned := y == my
				diagonal := absInt(y-my) == absInt(x-mx) || absInt(y-my) == absInt(z-mz)
				nearMetalZ := z == mz && absInt(x-mx)+absInt(y-my) < 24
				rayDistance := absInt(x-mx) + absInt(y-my) + absInt(z-mz)
				if (aligned && absInt(x-mx)+absInt(z-mz) < 30) || nearMetalZ || (diagonal && rayDistance < 22) {
					v.Streak[idx] = true
					if (aligned || nearMetalZ) && v.HU[idx] < 900 {
						v.HU[idx] = 900 + int16(rayDistance*17)
					}
				}
			}
		}
	}
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
