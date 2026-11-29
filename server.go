package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
)

//go:embed web/index.html web/style.css web/app.js
var embeddedWeb embed.FS

type Server struct {
	scene Scene
}

func NewServer(scene Scene) *Server {
	return &Server{scene: scene}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, err := fs.Sub(embeddedWeb, "web")
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(sub))
	mux.HandleFunc("/api/render", s.handleRender)
	mux.HandleFunc("/api/stats", s.handleStats)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "ok")
	})
	mux.Handle("/", files)
	return mux
}

func (s *Server) handleRender(w http.ResponseWriter, r *http.Request) {
	report := s.reportFromRequest(r)
	canvas := report.Render()
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	var err error
	if r.URL.Query().Get("full") == "1" {
		err = canvas.WritePNG(w)
	} else {
		err = canvas.WritePNGRegion(w, 34, 128, 1068, 764)
	}
	if err != nil {
		log.Printf("render: %v", err)
	}
}

func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	report := s.reportFromRequest(r)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(statsResponse(report)); err != nil {
		log.Printf("stats: %v", err)
	}
}

func (s *Server) reportFromRequest(r *http.Request) *Report {
	q := r.URL.Query()
	mode := ParseView(q.Get("view"))
	active := intParam(q.Get("sensor"), 0)
	sensors := append([]Sensor(nil), s.scene.Sensors...)
	if active < 0 {
		active = 0
	}
	if active >= len(sensors) {
		active = len(sensors) - 1
	}
	if active >= 0 && len(sensors) > 0 {
		sensors[active].Yaw = normalizeDegrees(floatParam(q.Get("yaw"), sensors[active].Yaw))
		sensors[active].Pitch = clampFloat(floatParam(q.Get("pitch"), sensors[active].Pitch), 18, 86)
		sensors[active].Range = clampFloat(floatParam(q.Get("range"), sensors[active].Range), 2.5, 12)
		sensors[active].HFOV = clampFloat(floatParam(q.Get("hfov"), sensors[active].HFOV), 35, 150)
		sensors[active].VFOV = clampFloat(floatParam(q.Get("vfov"), sensors[active].VFOV), 25, 110)
	}
	threshold := clampFloat(floatParam(q.Get("threshold"), 0.30), 0.05, 0.90)
	return BuildReport(s.scene, sensors, mode, threshold, active)
}

func normalizeDegrees(v float64) float64 {
	v = math.Mod(v, 360)
	if v < 0 {
		v += 360
	}
	return v
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func floatParam(raw string, fallback float64) float64 {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	return v
}

func intParam(raw string, fallback int) int {
	if strings.TrimSpace(raw) == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

type SensorResponse struct {
	Name        string  `json:"name"`
	X           float64 `json:"x"`
	Y           float64 `json:"y"`
	Height      float64 `json:"height"`
	Yaw         float64 `json:"yaw"`
	Pitch       float64 `json:"pitch"`
	HFOV        float64 `json:"hfov"`
	VFOV        float64 `json:"vfov"`
	Range       float64 `json:"range"`
	Color       string  `json:"color"`
	CoveredArea float64 `json:"coveredArea"`
	BlockedArea float64 `json:"blockedArea"`
	MeanQuality float64 `json:"meanQuality"`
}

type StatsResponse struct {
	Mode          string           `json:"mode"`
	Label         string           `json:"label"`
	Threshold     float64          `json:"threshold"`
	Active        int              `json:"active"`
	TargetArea    float64          `json:"targetArea"`
	CoveredArea   float64          `json:"coveredArea"`
	BlindArea     float64          `json:"blindArea"`
	BlockedArea   float64          `json:"blockedArea"`
	RedundantArea float64          `json:"redundantArea"`
	CoveredPct    float64          `json:"coveredPct"`
	BlindPct      float64          `json:"blindPct"`
	MeanQuality   float64          `json:"meanQuality"`
	MeanCovered   float64          `json:"meanCovered"`
	Sensors       []SensorResponse `json:"sensors"`
}

func statsResponse(r *Report) StatsResponse {
	resp := StatsResponse{
		Mode: r.Mode.Key(), Label: r.Mode.Label(), Threshold: r.Threshold, Active: r.Active,
		TargetArea: r.Stats.TargetArea, CoveredArea: r.Stats.CoveredArea,
		BlindArea: r.Stats.BlindArea, BlockedArea: r.Stats.BlockedArea,
		RedundantArea: r.Stats.RedundantArea, CoveredPct: r.Stats.CoveredPct,
		BlindPct: r.Stats.BlindPct, MeanQuality: r.Stats.MeanQuality,
		MeanCovered: r.Stats.MeanCovered,
	}
	for i, s := range r.Sensors {
		idx := sensorIndexInScene(r.Scene, s.Name)
		sr := SensorResponse{
			Name: s.Name, X: s.Pos.X, Y: s.Pos.Y, Height: s.Pos.Z,
			Yaw: s.Yaw, Pitch: s.Pitch, HFOV: s.HFOV, VFOV: s.VFOV,
			Range: s.Range, Color: sensorColorHex(idx),
		}
		if i < len(r.Stats.Sensors) {
			st := r.Stats.Sensors[i]
			sr.CoveredArea = st.CoveredArea
			sr.BlockedArea = st.BlockedArea
			sr.MeanQuality = st.MeanQuality
		}
		resp.Sensors = append(resp.Sensors, sr)
	}
	return resp
}

func sensorColorHex(i int) string {
	hexes := []string{
		"#68e8d2", "#ffd166", "#80aaff", "#ff8fa3", "#c3ef81", "#d9a7ff",
	}
	if len(hexes) == 0 {
		return "#ffffff"
	}
	return hexes[((i%len(hexes))+len(hexes))%len(hexes)]
}
