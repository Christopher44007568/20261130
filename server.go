package main

import (
	"embed"
	"image"
	"image/png"
	"log"
	"net/http"
	"strconv"
)

//go:embed static/index.html
var staticFiles embed.FS

type Server struct {
	volume Volume
}

func NewServer(volume Volume) *Server {
	return &Server{volume: volume}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.handleIndex)
	mux.HandleFunc("GET /slice", s.handleSlice)
	mux.HandleFunc("GET /volume3d", s.handleVolume3D)
	return mux
}

func (s *Server) handleIndex(writer http.ResponseWriter, request *http.Request) {
	content, err := staticFiles.ReadFile("static/index.html")
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	writer.Header().Set("Content-Type", "text/html; charset=utf-8")
	writer.Write(content)
}

func (s *Server) handleSlice(writer http.ResponseWriter, request *http.Request) {
	plane := request.URL.Query().Get("plane")
	if plane != "axial" && plane != "coronal" && plane != "sagittal" {
		http.Error(writer, "unsupported plane", http.StatusBadRequest)
		return
	}
	anchor := parseAnchor(request, s.volume)
	window := parseWindow(request)
	img := RenderSlice(s.volume, plane, anchor, window)
	writePNG(writer, img)
}

func (s *Server) handleVolume3D(writer http.ResponseWriter, request *http.Request) {
	anchor := parseAnchor(request, s.volume)
	window := parseWindow(request)
	img := RenderVolume3D(s.volume, anchor, window)
	writePNG(writer, img)
}

func parseAnchor(request *http.Request, volume Volume) Anchor {
	query := request.URL.Query()
	return Anchor{
		X: clampInt(queryInt(query, "x", volume.Width/2), 0, volume.Width-1),
		Y: clampInt(queryInt(query, "y", volume.Height/2), 0, volume.Height-1),
		Z: clampInt(queryInt(query, "z", volume.Depth/2), 0, volume.Depth-1),
	}
}

func parseWindow(request *http.Request) Window {
	query := request.URL.Query()
	return Window{
		Level: clampInt(queryInt(query, "level", 40), -1000, 3000),
		Width: clampInt(queryInt(query, "width", 1600), 1, 4000),
	}
}

func queryInt(query map[string][]string, key string, fallback int) int {
	values, ok := query[key]
	if !ok || len(values[0]) == 0 {
		return fallback
	}
	value, err := strconv.Atoi(values[0])
	if err != nil {
		return fallback
	}
	return value
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func writePNG(writer http.ResponseWriter, img image.Image) {
	writer.Header().Set("Content-Type", "image/png")
	writer.Header().Set("Cache-Control", "no-store")
	if err := png.Encode(writer, img); err != nil {
		log.Printf("encode png: %v", err)
	}
}
