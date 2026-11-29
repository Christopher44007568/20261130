package main

import "math"

// hash2/hash3 是确定性的格子哈希，给程序化纹理提供随机基色与噪声。
func hash2(x, y int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h) / float64(1<<32)
}

func hash3(x, y, z int) float64 {
	h := uint32(x)*374761393 + uint32(y)*668265263 + uint32(z)*1442695041
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h) / float64(1<<32)
}

func smooth(t float64) float64 { return t * t * (3 - 2*t) }

func lerpF(a, b, t float64) float64 { return a + (b-a)*t }

// valueNoise 在三维连续空间上做三线性平滑噪声，输出 [0,1)。
func valueNoise(p Vec3) float64 {
	xi, yi, zi := math.Floor(p.X), math.Floor(p.Y), math.Floor(p.Z)
	tx, ty, tz := smooth(p.X-xi), smooth(p.Y-yi), smooth(p.Z-zi)
	c := func(dx, dy, dz int) float64 {
		return hash3(int(xi)+dx, int(yi)+dy, int(zi)+dz)
	}
	a := lerpF(lerpF(c(0, 0, 0), c(1, 0, 0), tx), lerpF(c(0, 1, 0), c(1, 1, 0), tx), ty)
	b := lerpF(lerpF(c(0, 0, 1), c(1, 0, 1), tx), lerpF(c(0, 1, 1), c(1, 1, 1), tx), ty)
	return lerpF(a, b, tz)
}

func fbm(p Vec3) float64 {
	return 0.65*valueNoise(p) + 0.35*valueNoise(p.Scale(2.13).Add(Vec3{17.3, 9.1, 4.7}))
}

// brickWall 生成带灰缝的错缝砖墙，颜色在砖间做轻微随机变化。
func brickWall(p Vec3) Vec3 {
	const (
		bw, bh = 0.52, 0.24
		mortar = 0.022
	)
	row := math.Floor(p.Y / bh)
	offset := 0.0
	if int(row)&1 == 1 {
		offset = bw / 2
	}
	fx := p.X + offset
	col := math.Floor(fx / bw)
	ux := math.Mod(fx, bw)
	if ux < 0 {
		ux += bw
	}
	uy := math.Mod(p.Y, bh)
	if uy < 0 {
		uy += bh
	}
	seam := ux < mortar || uy < mortar
	baseR := 0.55 + 0.13*hash2(int(row), int(col))
	variation := 0.92 + 0.16*fbm(p.Scale(7))
	if seam {
		return Vec3{0.62, 0.60, 0.56}.Scale(0.82 + 0.2*fbm(p.Scale(5)))
	}
	return Vec3{baseR, baseR * 0.42, baseR * 0.30}.Scale(variation)
}

// albedoAt 依据材质纹理与命中位置计算反照率（含细微凹凸感的颜色变化）。
func albedoAt(mat Material, p, n Vec3) Vec3 {
	switch mat.Tex {
	case texBrick:
		return brickWall(p)
	case texPlaster:
		return mat.Base.Scale(0.9 + 0.2*fbm(p.Scale(3)))
	case texUnderside:
		// 挑台底面：深色哑光混凝土，噪声让反弹光仍能显出肌理。
		return mat.Base.Scale(0.75 + 0.45*fbm(p.Scale(4)))
	case texWood:
		plank := math.Mod(math.Floor(p.X*2.4)+math.Floor(p.Z*2.4)*0.0, 1)
		grain := 0.85 + 0.3*fbm(Vec3{p.X * 6, p.Y * 3, p.Z * 6})
		shade := 0.92 + 0.12*hash2(int(plank), 7)
		return mat.Base.Scale(grain * shade)
	case texStone:
		// 大块石材地砖，接缝处压暗，表面有云雾状纹理。
		const tile = 1.0
		fx := math.Mod(p.X, tile)
		fz := math.Mod(p.Z, tile)
		if fx < 0 {
			fx += tile
		}
		if fz < 0 {
			fz += tile
		}
		joint := 0.92
		if fx < 0.015 || fz < 0.015 {
			joint = 0.55
		}
		return mat.Base.Scale((0.85 + 0.3*fbm(p.Scale(2.5))) * joint)
	case texMetal:
		return mat.Base.Scale(0.9 + 0.2*fbm(p.Scale(10)))
	case texCeil:
		return mat.Base.Scale(0.94 + 0.1*fbm(p.Scale(2)))
	default:
		return mat.Base
	}
}
