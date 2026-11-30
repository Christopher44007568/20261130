package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"roadtrace/internal/render"
	"roadtrace/internal/route"
)

//go:embed web/*
var webFiles embed.FS

type pageData struct {
	Scene    template.HTML
	Duration float64
}

type app struct {
	track    *route.Track
	renderer *render.Renderer
	page     *template.Template
	duration float64
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	exportDir := flag.String("export", "", "write a four-frame SVG snapshot to this directory and exit")
	baseTime := flag.Float64("t", 2.40, "snapshot time for -export")
	flag.Parse()

	track := route.NewTrack(route.DefaultRoute())
	r := render.New(track)
	if *exportDir != "" {
		if err := exportSnapshot(r, track, *exportDir, *baseTime); err != nil {
			log.Fatal(err)
		}
		fmt.Printf("wrote four-frame snapshot to %s\n", *exportDir)
		return
	}

	tmpl, err := template.ParseFS(webFiles, "web/index.html")
	if err != nil {
		log.Fatal(err)
	}
	staticFS, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	a := &app{track: track, renderer: r, page: tmpl, duration: track.Duration()}

	mux := http.NewServeMux()
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("/", a.handleIndex)
	mux.HandleFunc("/api/scene", a.handleScene)
	mux.HandleFunc("/api/telemetry", a.handleTelemetry)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "ok")
	})

	server := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 4 * time.Second,
		IdleTimeout:       45 * time.Second,
	}
	fmt.Printf("RoadTrace listening on http://localhost%s\n", *addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}

func (a *app) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	scene := a.renderer.SceneHTML(0)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := a.page.Execute(w, pageData{Scene: template.HTML(scene), Duration: a.duration}); err != nil {
		log.Printf("render index: %v", err)
	}
}

func (a *app) handleScene(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	seconds := queryTime(r)
	state := a.track.AtTime(seconds)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Sim-Time", strconv.FormatFloat(state.Time, 'f', 4, 64))
	w.Header().Set("X-Sim-Speed", strconv.FormatFloat(state.Speed, 'f', 4, 64))
	w.Header().Set("X-Sim-Progress", strconv.FormatFloat(state.Progress, 'f', 5, 64))
	w.Header().Set("X-Sim-Duration", strconv.FormatFloat(a.duration, 'f', 4, 64))
	fmt.Fprint(w, a.renderer.SceneHTML(seconds))
}

type vecJSON struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	Z float64 `json:"z"`
}

type wheelJSON struct {
	Center      vecJSON `json:"center"`
	Contact     vecJSON `json:"contact"`
	ContactGapM float64 `json:"contact_gap_m"`
}

type telemetryJSON struct {
	Time           float64     `json:"time"`
	Duration       float64     `json:"duration"`
	Progress       float64     `json:"progress"`
	SpeedMPS       float64     `json:"speed_mps"`
	Position       vecJSON     `json:"position"`
	Tangent        vecJSON     `json:"tangent"`
	BodyClearanceM float64     `json:"body_clearance_m"`
	Wheels         []wheelJSON `json:"wheels"`
	LoopDistanceM  float64     `json:"loop_distance_m"`
	Interpolation  string      `json:"interpolation"`
}

func (a *app) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	state := a.track.AtTime(queryTime(r))
	car := a.track.PlaceVehicle(state)
	wheels := make([]wheelJSON, len(car.Wheels))
	for i, wheel := range car.Wheels {
		ground := a.track.TerrainAt(state.Pose.Distance+wheel.LocalZ, route.LaneOffset+wheel.LocalX)
		wheels[i] = wheelJSON{
			Center:      toVecJSON(wheel.Center),
			Contact:     toVecJSON(wheel.Contact),
			ContactGapM: wheel.Center.Y - route.WheelRadius - ground,
		}
	}
	payload := telemetryJSON{
		Time:           state.Time,
		Duration:       a.duration,
		Progress:       state.Progress,
		SpeedMPS:       state.Speed,
		Position:       toVecJSON(state.Pose.Position),
		Tangent:        toVecJSON(state.Pose.Forward),
		BodyClearanceM: car.Clearance,
		Wheels:         wheels,
		LoopDistanceM:  a.track.TotalDistance(),
		Interpolation:  "time-keyframe-lerp -> arc-length -> analytic spline",
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(payload)
}

func toVecJSON(v route.Vec3) vecJSON {
	return vecJSON{X: v.X, Y: v.Y, Z: v.Z}
}

func queryTime(r *http.Request) float64 {
	raw := r.URL.Query().Get("t")
	if raw == "" {
		return 0
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0
	}
	return value
}

func exportSnapshot(r *render.Renderer, track *route.Track, dir string, seconds float64) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	for _, frame := range r.Frames(seconds) {
		name := filepath.Join(dir, fmt.Sprintf("frame-%02d.svg", frame.Index+1))
		if err := os.WriteFile(name, []byte(frame.SVG), 0o644); err != nil {
			return err
		}
	}
	state := track.AtTime(seconds)
	doc := "<!doctype html><meta charset=\"utf-8\"><title>RoadTrace snapshot</title>" +
		"<style>body{margin:0;padding:24px;background:#0b1115;color:#ece9dd;font-family:sans-serif}" +
		".frame-grid{display:grid;grid-template-columns:1fr 1fr;gap:14px}" +
		".frame-card{border:1px solid #28383b;border-radius:9px;overflow:hidden;background:#10181b}" +
		".frame-svg{display:block;width:100%;height:auto}.frame-top,.frame-bottom{display:none}" +
		".telemetry{margin-top:14px}</style>" + r.SceneHTML(state.Time)
	return os.WriteFile(filepath.Join(dir, "scene.html"), []byte(doc), 0o644)
}
