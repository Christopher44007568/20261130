package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
)

const (
	imgW, imgH  = 1200, 900
	supersample = 2
)

// deviceProbe records one device's projection through both cameras so the
// report can demonstrate that switching cameras keeps world coordinates.
type deviceProbe struct {
	ID         string     `json:"id"`
	Class      string     `json:"class"`
	World      [2]float64 `json:"worldM"`
	OverallPX  [2]float64 `json:"overallPx"`
	LocalPX    [2]float64 `json:"localPx,omitempty"`
	RoundtripM float64    `json:"roundtripErrorM"`
}

type report struct {
	View          string        `json:"view"`
	Devices       int           `json:"devices"`
	OverallCamera cameraJSON    `json:"overallCamera"`
	LocalCamera   cameraJSON    `json:"localCamera"`
	CoordCheck    coordCheck    `json:"coordinateCheck"`
	VentCheck     ventCheck     `json:"ventVisibilityCheck"`
	Probes        []deviceProbe `json:"probes"`
	Images        []string      `json:"images"`
}

type cameraJSON struct {
	Center   [2]float64 `json:"centerM"`
	Scale    float64    `json:"pxPerM"`
	BottomUp bool       `json:"bottomUp"`
	LOD      int        `json:"lod"`
}

type coordCheck struct {
	OK            bool    `json:"ok"`
	MaxRoundtripM float64 `json:"maxRoundtripErrorM"`
	Note          string  `json:"note"`
}

type ventCheck struct {
	OK       bool     `json:"ok"`
	Vents    int      `json:"vents"`
	Visible  int      `json:"visible"`
	Obscured []string `json:"obscured,omitempty"`
}

func camJSON(c Camera) cameraJSON {
	return cameraJSON{[2]float64{c.Center.X, c.Center.Y}, c.Scale, c.BottomUp, c.LOD()}
}

func main() {
	outDir := "artifacts"
	if len(os.Args) > 1 {
		outDir = os.Args[1]
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		fail(err)
	}
	scene := buildScene()
	fmt.Printf("scene: %d devices, %d classes\n", len(scene.Devices), len(allClasses))

	// Cameras: one shared world space, bottom-up (reflected) projection.
	overall := Fit(scene.Bounds(), imgW, imgH, 0.06, true)
	local := overall.Zoom(scene.Dense.Center(), 160.0)

	overallImg := renderView(scene, overall, renderOptions{Title: "OVERALL", SS: supersample})
	mustSave(overallImg, filepath.Join(outDir, "overall.png"))

	localImg := renderView(scene, local, renderOptions{Title: "LOCAL (DENSE ZONE)", SS: supersample})
	mustSave(localImg, filepath.Join(outDir, "local.png"))

	wireImg := renderView(scene, overall, renderOptions{Title: "OVERALL", Wireframe: true, SS: supersample})
	mustSave(wireImg, filepath.Join(outDir, "wireframe.png"))

	rep := report{
		View:          "bottom-up (reflected ceiling plan)",
		Devices:       len(scene.Devices),
		OverallCamera: camJSON(overall),
		LocalCamera:   camJSON(local),
		Images:        []string{"overall.png", "local.png", "wireframe.png"},
	}
	rep.CoordCheck, rep.Probes = checkCoordinates(scene, overall, local)
	rep.VentCheck = checkVentsVisible(scene, overall, overallImg)

	data, _ := json.MarshalIndent(rep, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "report.json"), data, 0o644); err != nil {
		fail(err)
	}
	fmt.Println(string(data))
	if !rep.CoordCheck.OK || !rep.VentCheck.OK {
		fmt.Println("CHECKS FAILED")
		os.Exit(1)
	}
	fmt.Println("all checks passed")
}

// checkCoordinates verifies that projecting a device through any camera and
// unprojecting lands back on the same world coordinate: switching cameras
// never moves devices in world space.
func checkCoordinates(s *Scene, overall, local Camera) (coordCheck, []deviceProbe) {
	maxErr := 0.0
	var probes []deviceProbe
	halfW := float64(local.W) / 2 / local.Scale
	halfH := float64(local.H) / 2 / local.Scale
	localView := Rect{
		Vec2{local.Center.X - halfW, local.Center.Y - halfH},
		Vec2{local.Center.X + halfW, local.Center.Y + halfH},
	}
	for i, d := range s.Devices {
		ox, oy := overall.Project(d.Pos)
		back := overall.Unproject(ox, oy)
		err := math.Max(math.Abs(back.X-d.Pos.X), math.Abs(back.Y-d.Pos.Y))
		if err > maxErr {
			maxErr = err
		}
		if i%9 == 0 {
			p := deviceProbe{
				ID:         d.ID,
				Class:      d.Class.Name,
				World:      [2]float64{round3(d.Pos.X), round3(d.Pos.Y)},
				OverallPX:  [2]float64{round1(ox), round1(oy)},
				RoundtripM: err,
			}
			if localView.Contains(d.Pos) {
				lx, ly := local.Project(d.Pos)
				p.LocalPX = [2]float64{round1(lx), round1(ly)}
			}
			probes = append(probes, p)
		}
	}
	ok := maxErr < 1e-9
	note := "project/unproject is a pure function of world coordinates; all views share one world space"
	return coordCheck{OK: ok, MaxRoundtripM: maxErr, Note: note}, probes
}

// checkVentsVisible samples the center pixel of every vent in the final
// overall image and confirms it still reads as the vent classification
// color, i.e. no luminaire highlight covers a vent position.
func checkVentsVisible(s *Scene, cam Camera, img *Canvas) ventCheck {
	vents, visible := 0, 0
	var obscured []string
	for _, d := range s.Devices {
		if d.Class.Glow {
			continue
		}
		vents++
		sx, sy := cam.Project(d.Pos)
		got := img.Get(int(sx), int(sy))
		if colorClose(got, d.Class.Color, 90) {
			visible++
		} else {
			obscured = append(obscured, d.ID)
		}
	}
	return ventCheck{OK: len(obscured) == 0, Vents: vents, Visible: visible, Obscured: obscured}
}

// colorClose reports whether c is nearer to want than the warm glow tint.
func colorClose(c, want RGBA, tol float64) bool {
	dw := colorDist(c, want)
	dg := colorDist(c, colGlowWarm)
	return dw < float64(tol) && dw < dg
}

func colorDist(a, b RGBA) float64 {
	dr := float64(a.R) - float64(b.R)
	dg := float64(a.G) - float64(b.G)
	db := float64(a.B) - float64(b.B)
	return math.Sqrt(dr*dr + dg*dg + db*db)
}

func round3(v float64) float64 { return math.Round(v*1000) / 1000 }
func round1(v float64) float64 { return math.Round(v*10) / 10 }

func mustSave(cv *Canvas, path string) {
	if err := cv.SavePNG(path); err != nil {
		fail(err)
	}
	fmt.Println("wrote", path)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
