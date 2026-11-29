package main

import (
	"fmt"
	"math"
	"strings"
)

// renderTerm 渲染三联视图（视点 / 可见区 / 阴影区）+ 地平线剖面图。
// 使用半块字符，上像素为前景色、下像素为背景色。
func renderTerm(v *Viewshed, view float64, w, h int, computeMs float64) string {
	const chartH = 6
	panelRows := h - 1 - 1 - chartH - 1 // HUD + 面板标题 + 剖面图 + 帮助行
	if panelRows < 4 {
		panelRows = 4
	}
	pw := (w - 4) / 3 // 每面板字符宽
	if pw < 8 {
		pw = 8
	}
	pixH := panelRows * 2 // 像素行数
	scale := view / float64(pw)

	var b strings.Builder
	b.Grow(w * h * 20)

	fmt.Fprintf(&b, "\x1b[1;37m视点(%.0f, %.0f) 地面 %.0fm 观测高度 %.1fm 视窗 %.0fm 射线 %d 计算 %.0fms\x1b[0m\n",
		v.Ox, v.Oy, Height(v.Ox, v.Oy), v.Eye, view, v.Rays, computeMs)

	titles := [3]string{"shi dian", "ke jian qu", "yin ying qu"}
	titles = [3]string{"\u89c6\u70b9", "\u53ef\u89c1\u533a", "\u9634\u5f71\u533a(\u906e\u853d\u5e26)"}
	for i, t := range titles {
		w2 := len([]rune(t)) * 2
		pad := (pw - w2) / 2
		if pad < 0 {
			pad = 0
		}
		fmt.Fprintf(&b, "\x1b[1;36m%s%s\x1b[0m", strings.Repeat(" ", pad), t)
		if rem := pw - pad - w2; rem > 0 {
			b.WriteString(strings.Repeat(" ", rem))
		}
		if i < 2 {
			b.WriteString("  ")
		}
	}
	b.WriteByte('\n')

	lastFG, lastBG := [3]uint8{}, [3]uint8{}
	for row := 0; row < panelRows; row++ {
		for p := 0; p < 3; p++ {
			for col := 0; col < pw; col++ {
				wx := v.Ox + (float64(col)-float64(pw)/2)*scale
				wyTop := v.Oy + (float64(pixH)/2-float64(row*2))*scale
				wyBot := wyTop - scale
				fg := cellColor(v, wx, wyTop, panelKind(p))
				bg := cellColor(v, wx, wyBot, panelKind(p))
				if col == pw/2 && row*2 == pixH/2 {
					fg = [3]uint8{255, 255, 255}
				}
				if col == pw/2 && row*2+1 == pixH/2 {
					bg = [3]uint8{255, 255, 255}
				}
				if fg != lastFG || bg != lastBG {
					fmt.Fprintf(&b, "\x1b[38;2;%d;%d;%d;48;2;%d;%d;%dm",
						fg[0], fg[1], fg[2], bg[0], bg[1], bg[2])
					lastFG, lastBG = fg, bg
				}
				b.WriteString("\u2580")
			}
			b.WriteString("\x1b[0m  ")
			lastFG, lastBG = [3]uint8{}, [3]uint8{}
		}
		b.WriteByte('\n')
	}

	renderHorizonChart(&b, v, w, chartH)
	b.WriteString("\x1b[2mWASD/\u65b9\u5411\u952e \u79fb\u52a8\u89c6\u70b9  +/- \u89c2\u6d4b\u9ad8\u5ea6  z/x \u7f29\u653e  r \u91cd\u7f6e  q \u9000\u51fa\x1b[0m")
	return b.String()
}

// renderHorizonChart 绘制地平线线：各方位地平线仰角剖面，线以下即遮蔽区。
func renderHorizonChart(b *strings.Builder, v *Viewshed, w, rows int) {
	minA, maxA := math.Inf(1), math.Inf(-1)
	for _, a := range v.Horizon {
		minA = math.Min(minA, a)
		maxA = math.Max(maxA, a)
	}
	pad := (maxA - minA) * 0.15
	if pad < 0.005 {
		pad = 0.005
	}
	minA, maxA = minA-pad, maxA+pad

	rowOf := func(a float64) int {
		return int((maxA - a) / (maxA - minA) * float64(rows-1))
	}
	hrow := make([]int, w)
	for c := 0; c < w; c++ {
		az := 2 * math.Pi * float64(c) / float64(w)
		hrow[c] = rowOf(v.horizonAt(az, maxRayDist))
	}
	zeroRow := rowOf(0)
	for r := 0; r < rows; r++ {
		for c := 0; c < w; c++ {
			switch {
			case r == hrow[c]:
				b.WriteString("\x1b[96m\u2588\x1b[0m") // 地平线线
			case r > hrow[c]:
				b.WriteString("\x1b[38;5;238m\u2591\x1b[0m") // 地平线以下 = 遮蔽
			case r == zeroRow:
				b.WriteString("\x1b[90m\u2500\x1b[0m")
			default:
				b.WriteByte(' ')
			}
		}
		b.WriteByte('\n')
	}
	marks := map[int]byte{0: 'E', w / 4: 'N', w / 2: 'W', 3 * w / 4: 'S'}
	for c := 0; c < w; c++ {
		if m, ok := marks[c]; ok {
			fmt.Fprintf(b, "\x1b[93m%c\x1b[0m", m)
		} else {
			b.WriteByte(' ')
		}
	}
	fmt.Fprintf(b, "  horizon %.1f~%.1f deg\n", minA*180/math.Pi, maxA*180/math.Pi)
}
