package main

import (
	"math"
	"runtime"
	"sync"
)

// Frame 保存线性 HDR 的直接、间接与合成缓冲。
type Frame struct {
	W, H     int
	direct   []Vec3
	indirect []Vec3
}

func NewFrame(w, h int) *Frame {
	return &Frame{W: w, H: h, direct: make([]Vec3, w*h), indirect: make([]Vec3, w*h)}
}

// Render 以分层抽样逐像素累积，按行并行，结果为线性 HDR。
func Render(scene *Scene, cam *Camera, w, h, spp int) *Frame {
	frame := NewFrame(w, h)
	workers := runtime.NumCPU()
	rowCh := make(chan int, h)
	for y := 0; y < h; y++ {
		rowCh <- y
	}
	close(rowCh)
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			rng := newRNG(uint64(id)*1_000_003 + 0x9e3779b9)
			for y := range rowCh {
				for x := 0; x < w; x++ {
					var dSum, iSum Vec3
					for s := 0; s < spp; s++ {
						// 分层抖动：把像素均分成 spp 个格，格内随机。
						sx := rng.Float()
						sy := rng.Float()
						gu := (float64(x) + (float64(s)+sx)/float64(spp)) / float64(w)
						gv := (float64(y) + (float64(s)+sy)/float64(spp)) / float64(h)
						ray := cam.Ray(gu, 1-gv)
						res := tracePath(scene.mesh, ray, rng)
						dSum = dSum.Add(res.direct)
						iSum = iSum.Add(res.indirect)
					}
					idx := y*w + x
					frame.direct[idx] = dSum.Scale(1 / float64(spp))
					frame.indirect[idx] = iSum.Scale(1 / float64(spp))
				}
			}
		}(worker)
	}
	wg.Wait()
	return frame
}

// pixelTotal 返回该像素直接光与间接光之和。
func (f *Frame) pixelTotal(i int) Vec3 {
	return f.direct[i].Add(f.indirect[i])
}

// aces 是 Narkowicz 近似 ACES 电影级映射，肩部柔和压缩高光。
func aces(x float64) float64 {
	const a, b, c, d, e = 2.51, 0.03, 2.43, 0.59, 0.14
	return clamp01((x * (a*x + b)) / (x*(c*x+d) + e))
}

// localExposure 在对数亮度空间做高斯加权邻域估计，
// 暗部（如挑台底面）获得更高增益，亮部保持低增益以免糊掉砖墙纹理。
func localExposure(frame *Frame, indirectOnly bool, radius int, strength, globalGain float64) []Vec3 {
	w, h := frame.W, frame.H
	lum := make([]float64, w*h)
	for i := range lum {
		c := frame.pixelTotal(i)
		if indirectOnly {
			c = frame.indirect[i]
		}
		lum[i] = math.Log(c.Luminance() + 1e-4)
	}
	// 先横向再纵向的盒式滤波近似高斯，零依赖且开销小。
	blur := make([]float64, w*h)
	tmp := make([]float64, w*h)
	boxPass(lum, tmp, w, h, radius, true)
	boxPass(tmp, blur, w, h, radius, false)
	out := make([]Vec3, w*h)
	global := 0.0
	for _, l := range blur {
		global += l
	}
	global /= float64(w * h)
	for i := range out {
		c := frame.pixelTotal(i)
		if indirectOnly {
			c = frame.indirect[i].Scale(2.2) // 间接光整体很弱，先抬升便于观察。
		}
		// 邻域越暗，增益越大；strength 控制局部与全局曝光的混合。
		gain := math.Exp((global - blur[i]) * strength)
		gain = clamp(gain, 0.5, 2.6)
		exposed := c.Scale(gain * globalGain)
		// 软高光上限：先压缩极亮像素，再交给 ACES，
		// 保证亮部不会糊成一片而盖住砖墙纹理。
		exposed = Vec3{softClip(exposed.X), softClip(exposed.Y), softClip(exposed.Z)}
		out[i] = Vec3{aces(exposed.X), aces(exposed.Y), aces(exposed.Z)}
	}
	return out
}

// softClip 用平滑肩线把 HDR 高光压到有限范围，保留相对明暗。
func softClip(x float64) float64 {
	if x <= 1 {
		return x
	}
	return 1 + math.Log1p(x-1)*0.7
}

func boxPass(src, dst []float64, w, h, radius int, horizontal bool) {
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			sum, n := 0.0, 0.0
			if horizontal {
				lo := max(0, x-radius)
				hi := min(w-1, x+radius)
				for k := lo; k <= hi; k++ {
					sum += src[y*w+k]
					n++
				}
			} else {
				lo := max(0, y-radius)
				hi := min(h-1, y+radius)
				for k := lo; k <= hi; k++ {
					sum += src[k*w+x]
					n++
				}
			}
			dst[y*w+x] = sum / n
		}
	}
}

// toSRGB 对色调映射后的线性值做 gamma 编码。
func toSRGB(c Vec3) Vec3 {
	return Vec3{
		linearToSRGB(c.X),
		linearToSRGB(c.Y),
		linearToSRGB(c.Z),
	}
}

func linearToSRGB(x float64) float64 {
	x = clamp01(x)
	if x <= 0.0031308 {
		return 12.92 * x
	}
	return 1.055*math.Pow(x, 1/2.4) - 0.055
}
