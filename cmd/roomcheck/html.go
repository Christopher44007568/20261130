package main

import (
	"html/template"
	"os"

	"roomcheck/internal/check"
	"roomcheck/internal/layout"
	"roomcheck/internal/repair"
)

type htmlData struct {
	SceneName string
	Before    *check.Report
	Repair    *repair.Result
	Doors     []string
}

const htmlTpl = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>Room check - {{.SceneName}}</title>
<style>
body { font-family: sans-serif; margin: 24px; color: #263238; }
h1 { margin-bottom: 4px; }
.cards { display: flex; gap: 16px; flex-wrap: wrap; }
.card { border: 1px solid #cfd8dc; border-radius: 8px; padding: 12px; }
.card img { max-width: 640px; width: 100%; }
table { border-collapse: collapse; margin-top: 12px; }
td, th { border: 1px solid #cfd8dc; padding: 4px 10px; text-align: left; }
.bad { color: #c62828; font-weight: bold; }
.ok { color: #2e7d32; font-weight: bold; }
.warn { color: #ef6c00; font-weight: bold; }
code { background: #eceff1; padding: 1px 4px; border-radius: 4px; }
</style>
</head>
<body>
<h1>Room layout check — {{.SceneName}}</h1>
<p>Blocking conflicts before repair:
	{{if .Before.Pass}}<span class="ok">{{.Before.BlockCount}}</span>
	{{else}}<span class="bad">{{.Before.BlockCount}}</span>{{end}}
	&nbsp; warnings: <span class="warn">{{.Before.WarnCount}}</span>
</p>
{{if .Repair}}
<p>Repair:
	{{if .Repair.Success}}<span class="ok">SUCCESS</span>
	{{else}}<span class="bad">UNRESOLVED</span>{{end}}
	— {{len .Repair.Moves}} move(s), room outer contour changed:
	{{if .Repair.RoomChanged}}<span class="bad">true</span>{{else}}<span class="ok">false</span>{{end}}.
</p>
<table>
<tr><th>Furniture</th><th>From</th><th>To</th><th>Reason</th></tr>
{{range .Repair.Moves}}
<tr><td>{{.FurnitureID}}</td><td>({{printf "%.2f" .From.X}}, {{printf "%.2f" .From.Y}})</td>
<td>({{printf "%.2f" .To.X}}, {{printf "%.2f" .To.Y}})</td><td>{{.Reason}}</td></tr>
{{end}}
</table>
{{end}}
<h2>Top view</h2>
<div class="cards">
	<div class="card"><h3>Before</h3><img src="topview-before.svg" alt="before"></div>
	{{if .Repair}}<div class="card"><h3>After</h3><img src="topview-after.svg" alt="after"></div>{{end}}
</div>
<h2>Door close-ups</h2>
<div class="cards">
{{range .Doors}}
	<div class="card"><h3>{{.}}</h3><img src="door-{{.}}.svg" alt="{{.}}"></div>
{{end}}
</div>
<h2>Violations</h2>
<table>
<tr><th>Kind</th><th>Severity</th><th>Items</th><th>Angle</th><th>Measured / Required</th><th>Detail</th></tr>
{{range .Before.Violations}}
<tr>
	<td>{{.Kind}}</td>
	<td>{{if eq (printf "%s" .Severity) "block"}}<span class="bad">{{.Severity}}</span>{{else}}<span class="warn">{{.Severity}}</span>{{end}}</td>
	<td>{{.ItemA}} {{if .ItemB}}↔ {{.ItemB}}{{end}}{{if .DoorID}} (door {{.DoorID}}){{end}}</td>
	<td>{{if .AngleDeg}}{{printf "%.1f" .AngleDeg}}°{{end}}</td>
	<td>{{if .Measured}}{{printf "%.3f" .Measured}} / {{printf "%.3f" .Required}}{{end}}</td>
	<td>{{.Detail}}</td>
</tr>
{{else}}
<tr><td colspan="6" class="ok">No violations detected.</td></tr>
{{end}}
</table>
<p>Machine-readable data: <code>report.json</code>, terminal plans: <code>plan-before.txt</code>.</p>
</body>
</html>
`

func writeHTML(path string, scene *layout.Scene, before *check.Report, rr *repair.Result) error {
	doorIDs := make([]string, len(scene.Doors))
	for i := range scene.Doors {
		doorIDs[i] = scene.Doors[i].ID
	}
	data := htmlData{SceneName: scene.Name, Before: before, Repair: rr, Doors: doorIDs}
	tmpl, err := template.New("report").Parse(htmlTpl)
	if err != nil {
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := tmpl.Execute(f, data); err != nil {
		return err
	}
	return nil
}
