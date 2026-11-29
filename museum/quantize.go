package museum

import "image/color"

type rgbPx struct{ r, g, b uint8 }

// MedianCutPalette 用中位切分把图像颜色量化为最多 max 色的调色板。
// 纯标准库实现，供 image/gif 的调色板编码使用。
func MedianCutPalette(im *Image, max int) color.Palette {
	seen := make(map[rgbPx]struct{})
	var samples []rgbPx
	for i := 0; i < len(im.Pix); i += 4 {
		if im.Pix[i+3] == 0 {
			continue
		}
		p := rgbPx{im.Pix[i], im.Pix[i+1], im.Pix[i+2]}
		if _, ok := seen[p]; ok {
			continue
		}
		seen[p] = struct{}{}
		samples = append(samples, p)
	}
	if len(samples) == 0 {
		return color.Palette{color.RGBA{0, 0, 0, 255}}
	}

	boxes := [][]rgbPx{samples}
	for len(boxes) < max {
		idx, widest := -1, 0
		for i, box := range boxes {
			if len(box) < 2 {
				continue
			}
			ch := widestChannel(box)
			if d := channelSpan(box, ch); d > widest {
				widest = d
				idx = i
			}
		}
		if idx < 0 {
			break
		}
		box := boxes[idx]
		ch := widestChannel(box)
		sortByChannel(box, ch)
		mid := len(box) / 2
		boxes = append(boxes[:idx],
			append([][]rgbPx{box[:mid], box[mid:]}, boxes[idx+1:]...)...)
	}

	pal := make(color.Palette, 0, len(boxes)+1)
	pal = append(pal, color.RGBA{0, 0, 0, 255}) // 索引 0 留给背景
	for _, box := range boxes {
		var r, g, b int
		for _, p := range box {
			r += int(p.r)
			g += int(p.g)
			b += int(p.b)
		}
		n := len(box)
		pal = append(pal, color.RGBA{
			R: uint8(r / n), G: uint8(g / n), B: uint8(b / n), A: 255,
		})
	}
	return pal
}

func widestChannel(box []rgbPx) int {
	best, bestSpan := 0, -1
	for ch := 0; ch < 3; ch++ {
		if s := channelSpan(box, ch); s > bestSpan {
			bestSpan = s
			best = ch
		}
	}
	return best
}

func channelSpan(box []rgbPx, ch int) int {
	lo, hi := 255, 0
	for _, p := range box {
		v := channelVal(p, ch)
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	return hi - lo
}

func channelVal(p rgbPx, ch int) int {
	switch ch {
	case 1:
		return int(p.g)
	case 2:
		return int(p.b)
	default:
		return int(p.r)
	}
}

func sortByChannel(box []rgbPx, ch int) {
	// 样本数有限，插入排序简单稳定且无额外依赖。
	for i := 1; i < len(box); i++ {
		for j := i; j > 0 && channelVal(box[j-1], ch) > channelVal(box[j], ch); j-- {
			box[j-1], box[j] = box[j], box[j-1]
		}
	}
}
