package museum

import (
	"fmt"
	"strings"
)

// SelfCheck 运行五项结构不变量并返回文本报告。
func SelfCheck(layers []Layer, sweep []float64) string {
	bg, mid, fg := layers[0], layers[1], layers[2]
	var b strings.Builder
	pass := true

	b.WriteString("SELF-CHECK REPORT\n")
	b.WriteString("=================\n")

	// 1. 壁画覆盖率与最终可见度。
	bgCov := Coverage(bg)
	midCov := Coverage(mid)
	fgCov := Coverage(fg)
	visible := VisibleMural(layers, Camera{X: 0})
	ok1 := visible >= 0.5
	pass = pass && ok1
	writeLine(&b, ok1, "background mural stays visible",
		fmt.Sprintf("mural coverage %.1f%%, middle %.1f%%, foreground %.1f%%; visible mural %.1f%%",
			bgCov*100, midCov*100, fgCov*100, visible*100))

	// 2. 前景不遮死画面：覆盖率受控。
	ok2 := fgCov <= 0.20
	pass = pass && ok2
	writeLine(&b, ok2, "foreground never fills the frame",
		fmt.Sprintf("foreground opaque coverage %.1f%% (limit 20%%)", fgCov*100))

	// 3. 视差顺序：壁画位移 < 建筑 < 器物。
	// sweep 是 sin 往返：端点在 0、1/4 周期处达到峰值，取真实极值点比较位移。
	camA := Camera{X: 0}
	camB := Camera{X: sweepExtreme(sweep)}
	shiftBg := MeanShift(bg, camA, camB)
	shiftMid := MeanShift(mid, camA, camB)
	shiftFg := MeanShift(fg, camA, camB)
	ok3 := shiftBg < shiftMid && shiftMid < shiftFg
	pass = pass && ok3
	writeLine(&b, ok3, "parallax ordering mural < architecture < artifacts",
		fmt.Sprintf("mean pixel shifts mural %.2f, architecture %.2f, artifacts %.2f px",
			shiftBg, shiftMid, shiftFg))

	// 4. 深度平面不重叠：层间空隙 > 2 世界单位，相机仅 x 移动。
	gap1 := mid.Depth - fg.Depth
	gap2 := bg.Depth - mid.Depth
	ok4 := gap1 > 2 && gap2 > 2
	pass = pass && ok4
	writeLine(&b, ok4, "non-overlapping depth planes across camera sweep",
		fmt.Sprintf("plane gaps: %.1f and %.1f world units, camera moves in x only", gap1, gap2))

	// 5. 焦平面最锐利：在每个焦点下，对焦层自身区域边缘能量应最高。
	ok5 := true
	var detail []string
	for _, focusZ := range []float64{DepthBackground, DepthMiddle, DepthForeground} {
		eBg := EdgeEnergy(bg, focusZ)
		eMid := EdgeEnergy(mid, focusZ)
		eFg := EdgeEnergy(fg, focusZ)
		var focused, others float64
		switch focusZ {
		case DepthBackground:
			focused, others = eBg, maxF(eMid, eFg)
		case DepthMiddle:
			focused, others = eMid, maxF(eBg, eFg)
		default:
			focused, others = eFg, maxF(eBg, eMid)
		}
		if !(focused > others) {
			ok5 = false
		}
		detail = append(detail, fmt.Sprintf("z=%.1f{bg %.2f mid %.2f fg %.2f}",
			focusZ, eBg, eMid, eFg))
	}
	pass = pass && ok5
	writeLine(&b, ok5, "focused plane is sharpest (edge energy within each layer's own area)",
		strings.Join(detail, " "))

	if pass {
		b.WriteString("\nRESULT: ALL CHECKS PASSED\n")
	} else {
		b.WriteString("\nRESULT: SOME CHECKS FAILED\n")
	}
	return b.String()
}

func sweepExtreme(sweep []float64) float64 {
	extreme := sweep[0]
	for _, v := range sweep {
		if v > extreme {
			extreme = v
		}
	}
	return extreme
}

func maxF(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func writeLine(b *strings.Builder, ok bool, title, detail string) {
	status := "PASS"
	if !ok {
		status = "FAIL"
	}
	b.WriteString(fmt.Sprintf("[%s] %s\n        %s\n", status, title, detail))
}
