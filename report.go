package main

import (
	"fmt"
	"html"
	"os"
	"sort"
	"strings"
)

func WriteReport(path string, p Provenance, undoIDs []string) error {
	var b strings.Builder
	b.WriteString(`<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>雕塑摄影测量修复报告</title>
<style>
:root{--bg:#080d13;--panel:#111a24;--line:#263746;--ink:#e8eef3;--muted:#93a6b7;--accent:#53d1c6;--warn:#ff9a73}
*{box-sizing:border-box}body{margin:0;background:radial-gradient(circle at 50% 0,#142433 0,#080d13 48%,#070b10 100%);color:var(--ink);font:14px/1.6 ui-sans-serif,system-ui,"Noto Sans SC",sans-serif}
main{max-width:1480px;margin:0 auto;padding:40px 28px 70px}h1{font-size:30px;letter-spacing:.4px;margin:0 0 7px}sub,.muted{color:var(--muted)}
.meta{display:flex;flex-wrap:wrap;gap:8px 20px;margin:18px 0 28px;color:var(--muted);font-size:12px}
.tag{border:1px solid var(--line);border-radius:99px;padding:2px 10px;background:#0d1720}
.overview{width:100%;display:block;border:1px solid var(--line);border-radius:13px;background:#05080c}
.grid{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;margin-top:14px}
.card{background:var(--panel);border:1px solid var(--line);border-radius:12px;overflow:hidden}
.card h2{font-size:13px;margin:0;padding:12px 14px;color:var(--muted);font-weight:600;letter-spacing:.3px}
.card img{display:block;width:100%;background:#05080c}
.stats{display:grid;grid-template-columns:repeat(4,minmax(0,1fr));gap:12px;margin:24px 0}
.stat{background:#0e1721;border:1px solid var(--line);border-radius:10px;padding:14px}
.stat b{display:block;font-size:24px;color:var(--accent);font-variant-numeric:tabular-nums}.stat span{font-size:12px;color:var(--muted)}
.cols{display:grid;grid-template-columns:1.18fr .82fr;gap:16px}
section{background:var(--panel);border:1px solid var(--line);border-radius:12px;padding:17px;margin-bottom:16px}
section h3{font-size:15px;margin:0 0 12px}table{width:100%;border-collapse:collapse;font-size:12px}
th,td{text-align:left;padding:7px 8px;border-bottom:1px solid #23313e;vertical-align:top}th{color:var(--muted);font-weight:600}
td.mono,code{font-family:ui-monospace,SFMono-Regular,Consolas,monospace}code{color:#9fe7df;background:#0c161c;border:1px solid #1c3038;border-radius:5px;padding:1px 5px}
.good{color:#78d6a0}.bad{color:#ff8f8f}.warn{color:var(--warn)}
.note{border-left:3px solid var(--accent);padding:9px 12px;background:#0c1b20;color:#bcd0d5;margin-top:12px;border-radius:0 6px 6px 0}
.legend{font-size:12px;color:var(--muted)}.ramp{height:12px;margin:8px 0;border-radius:8px;background:linear-gradient(90deg,#0f3266,#087d87,#45b866,#efb82e,#c21f28)}
ul{margin:6px 0 0 18px;padding:0;color:var(--muted)}li{margin:5px 0}
.undo{display:flex;flex-wrap:wrap;gap:6px;margin-top:9px}.undo code{font-size:11px;color:#c9e9e4}
@media(max-width:920px){.grid,.cols{grid-template-columns:1fr}.stats{grid-template-columns:repeat(2,1fr)}}
</style></head><body><main>`)

	fmt.Fprintf(&b, `<h1>破损雕塑 · 边界感知曲面修复</h1>
<sub>原始扫描 → 保守补片 → 可审计来源 → 逐块撤销</sub>
<div class="meta"><span class="tag">schema: %s</span><span>生成 %s</span><span>输入 %s</span><span>来源哈希 <code>%s</code></span></div>
<img class="overview" src="overview.png" alt="原始扫描、修复后、修复区域色图">
<div class="grid">
<div class="card"><h2>01 · 原始扫描（缺洞与错位片）</h2><img src="original_scan.png" alt="原始扫描"></div>
<div class="card"><h2>02 · 修复后（保守封闭孔洞）</h2><img src="repaired.png" alt="修复后"></div>
<div class="card"><h2>03 · 修复区域色图</h2><img src="repair_heatmap.png" alt="修复区域色图"></div>
</div>`,
		html.EscapeString(p.Schema), html.EscapeString(p.GeneratedAt),
		html.EscapeString(p.InputKind), html.EscapeString(p.Original.VertexHash[:16]))

	activePatches := 0
	activeTriangles := 0
	for _, patch := range p.Patches {
		if patch.Status == "active" {
			activePatches++
			activeTriangles += patch.TriangleCount
		}
	}
	fmt.Fprintf(&b, `<div class="stats">
<div class="stat"><b>%d</b><span>原始三角面</span></div>
<div class="stat"><b>%d</b><span>修复后三角面</span></div>
<div class="stat"><b>%d / %d</b><span>活动来源块 / 全部块</span></div>
<div class="stat"><b>%.0f</b><span>补片轮廓位移</span></div>
</div>`, p.Original.Faces, p.Repaired.Faces, activePatches, len(p.Patches), p.Verification.PatchSilhouetteDelta)

	b.WriteString(`<div class="cols"><div>`)
	writePatchSection(&b, p, activeTriangles)
	writeBoundarySection(&b, p)
	b.WriteString(`</div><div>`)
	writeVerificationSection(&b, p)
	writeComponentSection(&b, p)
	writeFilesSection(&b, p, undoIDs)
	b.WriteString(`</div></div></main></body></html>`)
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

func writePatchSection(b *strings.Builder, p Provenance, activeTriangles int) {
	fmt.Fprintf(b, `<section><h3>来源块（每个 Pxx 可单独撤销）</h3>
<table><tr><th>ID</th><th>类型</th><th>边界</th><th>三角形</th><th>褶皱幅度</th><th>置信度</th><th>状态</th></tr>`)
	for _, patch := range p.Patches {
		statusClass := "good"
		if patch.Status != "active" {
			statusClass = "muted"
		}
		fmt.Fprintf(b, `<tr><td class="mono">%s</td><td>%s</td><td class="mono">%s</td><td>%d</td><td>%.5f</td><td>%.1f%%</td><td class="%s">%s</td></tr>`,
			patch.ID, patch.Kind, patch.BoundaryID, patch.TriangleCount,
			patch.FoldAmplitude, patch.Confidence*100, statusClass, patch.Status)
	}
	fmt.Fprintf(b, `</table><div class="note">补片仅复用孔洞边界顶点；原始顶点、面法向和衣褶几何不被平滑。活动补片共 %d 个三角形。<br>每个 Pxx 块可独立撤销，撤销只移除该块，不触碰其余修复。</div></section>`, activeTriangles)
}

func writeBoundarySection(b *strings.Builder, p Provenance) {
	b.WriteString(`<section><h3>边界识别</h3><table><tr><th>ID</th><th>分类</th><th>顶点</th><th>周长</th><th>面积</th><th>褶皱幅度</th></tr>`)
	for _, boundary := range p.Boundaries {
		kindClass := "good"
		if boundary.Kind != "hole" {
			kindClass = "muted"
		}
		fmt.Fprintf(b, `<tr><td class="mono">%s</td><td class="%s">%s</td><td>%d</td><td>%.4f</td><td>%.5f</td><td>%.5f</td></tr>`,
			boundary.ID, kindClass, boundary.Kind, len(boundary.Vertices),
			boundary.Perimeter, boundary.ProjectedArea, boundary.FoldAmplitude)
	}
	b.WriteString(`</table></section>`)
}

func writeVerificationSection(b *strings.Builder, p Provenance) {
	v := p.Verification
	yes := func(ok bool) string {
		if ok {
			return `<b class="good">true</b>`
		}
		return `<b class="bad">false</b>`
	}
	fmt.Fprintf(b, `<section><h3>轮廓与衣褶守卫</h3>
<p class="legend">原始顶点未修改: %s<br>原始面未修改: %s<br>补片仅用边界顶点: %s<br>所有面引用有效顶点: %s<br>补片越界顶点: <b class="good">%d</b><br>补片轮廓位移: <b>%.6f</b></p>
<p class="legend">修复热度：</p><div class="ramp"></div>
<p class="legend">蓝＝贴边接缝　绿/黄＝补片跨度增加　红＝较大三角跨度</p>
<div class="note">%s<br>%s</div></section>`,
		yes(v.OriginalVerticesUnmodified), yes(v.OriginalFacesUnmodified),
		yes(v.PatchUsesOnlyBoundaryVertices), yes(v.FacesReferenceExistingVertices),
		v.PatchVerticesOutsideScanBounds, v.PatchSilhouetteDelta,
		html.EscapeString(v.FoldGuard), html.EscapeString(v.SilhouetteGuard))
}

func writeComponentSection(b *strings.Builder, p Provenance) {
	b.WriteString(`<section><h3>连通组件</h3><table><tr><th>ID</th><th>面数</th><th>间距</th><th>状态</th></tr>`)
	for _, comp := range p.Components {
		state, class := "主体", "good"
		if comp.MisplacedCandidate {
			state, class = "错位候选 · 已隔离", "warn"
		} else if !comp.IsMain {
			state, class = "独立组件", "muted"
		}
		fmt.Fprintf(b, `<tr><td class="mono">%s</td><td>%d</td><td>%.4f</td><td class="%s">%s</td></tr>`,
			comp.ID, comp.FaceCount, comp.GapToMain, class, state)
	}
	b.WriteString(`</table></section>`)
}

func writeFilesSection(b *strings.Builder, p Provenance, undoIDs []string) {
	b.WriteString(`<section><h3>文件与撤销</h3><ul>
<li><code>original_scan.obj</code> / <code>repaired.obj</code>：<code>g</code> 组名即来源标签</li>
<li><code>provenance.json</code>：补片、边界、验证信息</li>
<li><code>boundaries.json</code> / <code>components.json</code>：诊断明细</li>
<li>逐块回退：<code>go run . -input 输入.obj -out 输出目录 -undo P02</code>，多个 ID 用逗号分隔</li>
</ul>`)
	ids := make([]string, 0, len(p.Patches))
	for _, patch := range p.Patches {
		ids = append(ids, patch.ID)
	}
	sort.Strings(ids)
	b.WriteString(`<div class="undo">`)
	for _, id := range ids {
		fmt.Fprintf(b, `<code>go run . -undo %s</code>`, id)
	}
	b.WriteString(`</div>`)
	if len(undoIDs) > 0 {
		fmt.Fprintf(b, `<p class="legend">本次已撤销: <code>%s</code></p>`, html.EscapeString(strings.Join(undoIDs, ",")))
	}
	b.WriteString(`</section>`)
}
