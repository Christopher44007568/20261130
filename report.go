package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Report is the machine-readable summary written to report.json.
type Report struct {
	SchemaVersion string   `json:"schemaVersion"`
	Name          string   `json:"name"`
	Units         string   `json:"units"`
	Nominal       Nominal  `json:"nominal"`
	Fit           Analysis `json:"fit"`
	Shaft         PartInfo `json:"shaft"`
	Bore          PartInfo `json:"bore"`
	Display       Display  `json:"display"`
}

type Nominal struct {
	ShaftRadiusMM        float64 `json:"shaftRadiusMM"`
	BoreRadiusMM         float64 `json:"boreRadiusMM"`
	HousingOuterRadiusMM float64 `json:"housingOuterRadiusMM"`
	NominalClearanceMM   float64 `json:"nominalClearanceMM"`
}

type PartInfo struct {
	Name           string         `json:"name"`
	NominalRadius  float64        `json:"nominalRadiusMM"`
	ToleranceMM    float64        `json:"tolerancePlusMinusMM"`
	DeviationField DeviationField `json:"deviationField"`
}

type Display struct {
	DeviationScale      float64 `json:"deviationExaggeration"`
	ScaleInvariant      bool    `json:"scaleInvariantFit"`
	ScaleInvariantError float64 `json:"scaleInvariantMaxErrorMM"`
	SignConvention      string  `json:"signConvention"`
}

func buildReport(a Analysis, scale, scaleErr float64, scaleOK bool) Report {
	return Report{
		SchemaVersion: "1.0",
		Name:          "Pump shaft / bearing housing",
		Units:         "mm",
		Nominal: Nominal{
			ShaftRadiusMM:        shaftNominalR,
			BoreRadiusMM:         boreNominalR,
			HousingOuterRadiusMM: housingOuterR,
			NominalClearanceMM:   boreNominalR - shaftNominalR,
		},
		Fit:   a,
		Shaft: PartInfo{"Drive shaft D40", shaftNominalR, shaftTol, shaftField},
		Bore:  PartInfo{"Housing bore D40", boreNominalR, boreTol, boreField},
		Display: Display{
			DeviationScale:      scale,
			ScaleInvariant:      scaleOK,
			ScaleInvariantError: scaleErr,
			SignConvention:      "positive deviation = surface moves radially outward (both parts); clearance = boreRadius - shaftRadius",
		},
	}
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

func writeCSV(path string, samples []Sample) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintln(f, "index,angle_deg,shaft_dev_mm,bore_dev_mm,shaft_radius_mm,bore_radius_mm,clearance_mm,interference,shaft_out_of_tolerance,bore_out_of_tolerance")
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}
	for i, s := range samples {
		fmt.Fprintf(f, "%d,%.6f,%.6f,%.6f,%.6f,%.6f,%.6f,%d,%d,%d\n",
			i, s.AngleDeg, s.ShaftDev, s.BoreDev, s.ShaftR, s.BoreR, s.Clearance,
			b2i(s.Interference()), b2i(s.ShaftOOT()), b2i(s.BoreOOT()))
	}
	return nil
}

func writeIndex(dir string, a Analysis, scale float64) error {
	html := fmt.Sprintf(`<!doctype html>
<html lang="zh"><head><meta charset="utf-8">
<title>Tolerance &amp; clearance map</title>
<style>
body{font-family:system-ui,"Noto Sans CJK SC",sans-serif;background:#f1f5f9;color:#0f172a;margin:24px}
h1{font-size:20px} .grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(420px,1fr));gap:16px}
figure{background:#fff;border:1px solid #dbe2ea;border-radius:8px;padding:12px;margin:0}
figcaption{font-size:13px;color:#64748b;margin-top:6px}
img{width:100%%;height:auto} .stats{margin:12px 0;font-size:14px}
</style></head><body>
<h1>轴 / 轴承孔 公差偏差与彩色间隙图</h1>
<p class="stats">名义间隙 %.3f mm ｜ 实测间隙 [%.4f, %.4f] mm ｜ 最差角 %.2f° ｜ 干涉样本 %d/%d（%.1f%%）｜ 偏差放大 ×%.0f（仅显示，真实配合不变）</p>
<div class="grid">
<figure><img src="nominal.svg" alt="nominal"><figcaption>名义模型</figcaption></figure>
<figure><img src="shaft.svg" alt="shaft"><figcaption>单件：轴偏差场</figcaption></figure>
<figure><img src="housing.svg" alt="housing"><figcaption>单件：孔偏差场</figcaption></figure>
<figure><img src="assembly.svg" alt="assembly"><figcaption>装配体彩色间隙图</figcaption></figure>
<figure><img src="detail.svg" alt="detail"><figcaption>局部超差区（最差角附近展开）</figcaption></figure>
</div>
<p class="stats">数据：<a href="clearance.csv">clearance.csv</a> ｜ <a href="report.json">report.json</a></p>
</body></html>
`, a.NominalClearanceMM, a.MinClearanceMM, a.MaxClearanceMM,
		a.WorstAngleDeg, a.InterferenceSamples, a.Sampling,
		100*a.InterferenceFraction, scale)
	return os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0o644)
}
