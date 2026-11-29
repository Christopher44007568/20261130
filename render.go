package main

import (
	"fmt"
	"io"
)

func RenderSVG(w io.Writer, scene CabinetScene, req RouteRequest, result *RouteResult, mesh *TubeMesh) error {
	var s svgCanvas
	s.printf(`<svg xmlns="http://www.w3.org/2000/svg" width="1200" height="760" viewBox="0 0 1200 760">`)
	s.printf(`<defs>
<linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
<stop offset="0" stop-color="#0b141a"/><stop offset="1" stop-color="#101f29"/>
</linearGradient>
<linearGradient id="panel" x1="0" y1="0" x2="0" y2="1">
<stop offset="0" stop-color="#122330"/><stop offset="1" stop-color="#0d1a23"/>
</linearGradient>
<clipPath id="cableClip"><rect x="20" y="68" width="760" height="620" rx="11"/></clipPath>
<filter id="shadow"><feDropShadow dx="0" dy="5" stdDeviation="7" flood-opacity="0.28"/></filter>
</defs>`)
	s.printf(`<rect width="1200" height="760" fill="url(#bg)"/>`)
	s.monoText(24, 20, 9, "#5f7d8a", "start", "CABINET HARNESS ENGINEERING VIEW")
	s.text(24, 45, 23, 700, "#edf5f7", "start", scene.Name+" | cabinet cable route")
	sub := fmt.Sprintf("%s -> %s   |   %.3f m   |   Rmin %.1f mm   |   %d collisions   |   %d reroute(s)",
		req.From.ID, req.To.ID, result.Path.Length, req.Config.MinBendRadius*1000,
		result.Collisions.Collisions, result.RerouteSteps)
	s.monoText(25, 63, 10, "#88a5b0", "start", sub)
	s.printf(`<g filter="url(#shadow)"><rect x="20" y="68" width="760" height="620" rx="11" fill="#0f1e28" stroke="#294757"/></g>`)
	s.printf(`<g clip-path="url(#cableClip)">`)
	s.rect(20, 68, 760, 620, 0, "url(#panel)", "none", 0, 1)
	panelEdgeColor := "#294757"
	s.line(780, 88, 780, 668, panelEdgeColor, 1, 0.8)
	cam := NewCamera(
		V(1.40, -1.58, 1.03),
		V(-0.02, -0.015, 0.275),
		V(0, 0, 1),
		37,
		760, 620, 400, 382,
	)
	sv := sceneView{scene: scene, cam: cam}
	sv.drawBase(&s)
	sv.drawCableSolid(&s, result.Path, mesh, req.Config.MinBendRadius)
	s.printf(`</g>`)

	drawHeatPanel(&s, result.Path, req, result, 808, 68, 372, 250)
	drawSectionsPanel(&s, result.Path, req, mesh, 808, 332, 372, 374)

	s.rect(24, 720, 1152, 26, 6, "#0f1e28", "#223d4b", 1, 0.9)
	s.monoText(36, 737, 8, "#7b98a4", "start",
		"SOLID: parallel-transport tube + caps  |  HEAT: Rmin/localR  |  SECTIONS: jacket, shield, copper strands")
	s.monoText(1164, 737, 8, "#d7b84c", "end",
		"ENDPOINT LOCK ON  |  PORT IDS PSU-P1 / MB-J7")

	s.printf(`</svg>`)
	_, err := io.WriteString(w, s.b.String())
	return err
}
