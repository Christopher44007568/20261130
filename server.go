package main

import (
	"encoding/json"
	"fmt"
	"image"
	_ "image/jpeg"
	"image/png"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"sync"

	"virtualmonitor/internal/monitor"
)

const maxUploadBytes = 24 << 20

type monitorServer struct {
	sourceMu   sync.RWMutex
	source     image.Image
	sourceName string
}

func newMonitorServer() *monitorServer {
	return &monitorServer{sourceName: "BUILT-IN PLATE"}
}

func (s *monitorServer) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", s.handleIndex)
	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler()))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = io.WriteString(w, "ok\n")
	})
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/frame", s.handleFrame)
	mux.HandleFunc("/api/render", s.handleFrame)
	mux.HandleFunc("/api/export", s.handleExport)
	mux.HandleFunc("/api/snapshot", s.handleExport)
	mux.HandleFunc("/api/source", s.handleSource)
	return mux
}

func (s *monitorServer) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	http.ServeFileFS(w, r, webAssets, "web/index.html")
}

func (s *monitorServer) handleConfig(w http.ResponseWriter, _ *http.Request) {
	payload := struct {
		Lenses   []monitor.Lens   `json:"lenses"`
		Presets  []monitor.Aspect `json:"presets"`
		Defaults struct {
			LensID   string  `json:"lensId"`
			FocusM   float64 `json:"focusM"`
			Aspect   string  `json:"aspect"`
			Width    int     `json:"width"`
			Height   int     `json:"height"`
			MinFocus float64 `json:"minFocusM"`
			MaxFocus float64 `json:"maxFocusM"`
		} `json:"defaults"`
		Source string `json:"source"`
	}{
		Lenses:  monitor.Lenses,
		Presets: monitor.Presets,
		Source:  s.currentSourceName(),
	}
	payload.Defaults.LensID = "prime50"
	payload.Defaults.FocusM = 3
	payload.Defaults.Aspect = "16:9"
	payload.Defaults.Width = monitor.DefaultWidth
	payload.Defaults.Height = monitor.DefaultHeight
	payload.Defaults.MinFocus = monitor.MinFocusM
	payload.Defaults.MaxFocus = monitor.MaxFocusM

	writeJSON(w, http.StatusOK, payload)
}

func (s *monitorServer) handleFrame(w http.ResponseWriter, r *http.Request) {
	params, mode, err := paramsFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	img := s.render(params, mode)
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store, max-age=0")
	w.Header().Set("X-Monitor-Focal-Mm", fmt.Sprintf("%.0f", params.Lens.FocalMM))
	w.Header().Set("X-Monitor-Aspect", params.Aspect.String())
	writePNG(w, img)
}

func (s *monitorServer) handleExport(w http.ResponseWriter, r *http.Request) {
	params, mode, err := paramsFromRequest(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	img := s.render(params, mode)
	name := exportFilename(params, mode)
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	writePNG(w, img)
}

func (s *monitorServer) handleSource(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, map[string]string{"source": s.currentSourceName()})
	case http.MethodDelete:
		s.sourceMu.Lock()
		s.source = nil
		s.sourceName = "BUILT-IN PLATE"
		s.sourceMu.Unlock()
		writeJSON(w, http.StatusOK, map[string]string{"source": "BUILT-IN PLATE"})
	case http.MethodPost:
		r.Body = http.MaxBytesReader(w, r.Body, maxUploadBytes)
		if err := r.ParseMultipartForm(8 << 20); err != nil {
			http.Error(w, "image upload is too large or malformed", http.StatusBadRequest)
			return
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			http.Error(w, "expected multipart field named file", http.StatusBadRequest)
			return
		}
		defer file.Close()
		img, format, err := image.Decode(file)
		if err != nil {
			http.Error(w, "unsupported image: use PNG or JPEG", http.StatusBadRequest)
			return
		}
		name := strings.TrimSpace(header.Filename)
		if name == "" {
			name = "UPLOADED " + strings.ToUpper(format)
		}
		s.sourceMu.Lock()
		s.source = img
		s.sourceName = name
		s.sourceMu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{
			"source": name,
			"width":  img.Bounds().Dx(),
			"height": img.Bounds().Dy(),
			"format": format,
		})
	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func (s *monitorServer) render(params monitor.Params, mode string) *image.RGBA {
	source := s.currentSource()
	if mode == "original" {
		return monitor.RenderOriginal(params, source)
	}
	return monitor.RenderMonitor(params, source)
}

func (s *monitorServer) currentSource() image.Image {
	s.sourceMu.RLock()
	defer s.sourceMu.RUnlock()
	return s.source
}

func (s *monitorServer) currentSourceName() string {
	s.sourceMu.RLock()
	defer s.sourceMu.RUnlock()
	if s.sourceName == "" {
		return "BUILT-IN PLATE"
	}
	return s.sourceName
}

func paramsFromRequest(r *http.Request) (monitor.Params, string, error) {
	query := r.URL.Query()
	params := monitor.DefaultParams()
	mode := strings.ToLower(strings.TrimSpace(query.Get("mode")))
	if mode == "" {
		mode = "monitor"
	}
	if mode != "monitor" && mode != "original" {
		return params, "", fmt.Errorf("mode must be monitor or original")
	}

	if value := firstQuery(query, "lens"); value != "" {
		lens, ok := monitor.LookupLens(value)
		if !ok {
			return params, "", fmt.Errorf("unknown lens %q", value)
		}
		params.Lens = lens
	}
	if value := firstQuery(query, "focus", "distance"); value != "" {
		focus, err := monitor.ParseFocus(value)
		if err != nil {
			return params, "", err
		}
		params.FocusM = focus
	}
	if value := firstQuery(query, "aspect", "ratio"); value != "" {
		aspect, err := monitor.ParseAspect(value)
		if err != nil {
			return params, "", err
		}
		params.Aspect = aspect
	}
	if value := firstQuery(query, "w", "width"); value != "" {
		width, err := strconv.Atoi(value)
		if err != nil {
			return params, "", fmt.Errorf("invalid width %q", value)
		}
		params.Width = width
	}
	if value := firstQuery(query, "h", "height"); value != "" {
		height, err := strconv.Atoi(value)
		if err != nil {
			return params, "", fmt.Errorf("invalid height %q", value)
		}
		params.Height = height
	}

	var err error
	if params.SafeFrame, err = boolQuery(query, "safe", true); err != nil {
		return params, "", err
	}
	if params.Thirds, err = boolQuery(query, "thirds", true); err != nil {
		return params, "", err
	}
	if params.Center, err = boolQuery(query, "center", true); err != nil {
		return params, "", err
	}
	if params.Mask, err = boolQuery(query, "mask", true); err != nil {
		return params, "", err
	}
	params = params.Normalize()
	return params, mode, nil
}

func boolQuery(query map[string][]string, key string, fallback bool) (bool, error) {
	value := firstQuery(query, key)
	if value == "" {
		return fallback, nil
	}
	switch strings.ToLower(value) {
	case "1", "true", "on", "yes":
		return true, nil
	case "0", "false", "off", "no":
		return false, nil
	default:
		return fallback, fmt.Errorf("%s must be true/false", key)
	}
}

func firstQuery(query map[string][]string, keys ...string) string {
	for _, key := range keys {
		if values := query[key]; len(values) > 0 && strings.TrimSpace(values[0]) != "" {
			return strings.TrimSpace(values[0])
		}
	}
	return ""
}

func exportFilename(params monitor.Params, mode string) string {
	focus := "inf"
	if !math.IsInf(params.FocusM, 1) {
		focus = fmt.Sprintf("%.2fm", params.FocusM)
	}
	name := fmt.Sprintf("%s_%s_%s_%s.png", mode, params.Lens.ID, params.Aspect.String(), focus)
	replacer := strings.NewReplacer(":", "-", "/", "-", " ", "_", "\\", "-", "\"", "")
	return replacer.Replace(strings.ToLower(name))
}

func writePNG(w io.Writer, img image.Image) {
	encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := encoder.Encode(w, img); err != nil {
		log.Printf("png encode: %v", err)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		log.Printf("json encode: %v", err)
	}
}
