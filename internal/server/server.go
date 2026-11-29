package server

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strconv"
	"strings"
	"time"

	"mri-scroll/internal/mri"
)

//go:embed web/*
var webFiles embed.FS

type Server struct {
	processed *mri.ProcessedSeries
	manifest  mri.Manifest
	dataDir   string
}

func New(processed *mri.ProcessedSeries, manifest mri.Manifest, dataDir string) *Server {
	return &Server{processed: processed, manifest: manifest, dataDir: dataDir}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/manifest", s.handleManifest)
	mux.HandleFunc("/api/frame", s.handleFrame)
	mux.Handle("/data/", http.StripPrefix("/data/", http.FileServer(http.Dir(s.dataDir))))
	webRoot, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", spaHandler(http.FileServer(http.FS(webRoot))))
	return securityHeaders(requestLog(mux))
}

func (s *Server) handleManifest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(s.manifest); err != nil {
		log.Printf("manifest: %v", err)
	}
}

func (s *Server) handleFrame(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	z, err := strconv.ParseFloat(r.URL.Query().Get("z"), 64)
	if err != nil || z < -1e9 || z > 1e9 {
		http.Error(w, "invalid z", http.StatusBadRequest)
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind == "" {
		kind = "corrected"
	}
	frame := s.processed.FrameAtZ(z)
	var data []byte
	switch kind {
	case "corrected":
		data, err = mri.RenderCorrectedPNG(s.processed, frame)
	case "error":
		data, err = mri.RenderErrorPNG(s.processed, frame)
	default:
		http.Error(w, "unknown frame kind", http.StatusBadRequest)
		return
	}
	if err != nil {
		http.Error(w, "render failed", http.StatusInternalServerError)
		return
	}
	header := w.Header()
	header.Set("Content-Type", "image/png")
	header.Set("Cache-Control", "public, max-age=3600")
	header.Set("X-Slice-Z", strconv.FormatFloat(frame.ZMM, 'f', 3, 64))
	header.Set("X-Slice-Low", strconv.Itoa(frame.LowSlice))
	header.Set("X-Slice-High", strconv.Itoa(frame.HighSlice))
	header.Set("X-Slice-Alpha", strconv.FormatFloat(frame.Alpha, 'f', 4, 64))
	header.Set("X-Mean-Error", strconv.FormatFloat(frame.MeanError, 'f', 6, 64))
	if frame.Interpolated {
		header.Set("X-Interpolated", "1")
	} else {
		header.Set("X-Interpolated", "0")
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

func spaHandler(fileServer http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if p == "." || p == "" || p == "index.html" {
			http.ServeFileFS(w, r, webFiles, "web/index.html")
			return
		}
		if _, err := fs.Stat(webFiles, "web/"+p); err != nil {
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			start := time.Now()
			next.ServeHTTP(w, r)
			log.Printf("%s %s %s", r.Method, r.URL.RequestURI(), time.Since(start).Round(time.Millisecond))
			return
		}
		next.ServeHTTP(w, r)
	})
}

func ListenAndServe(addr string, handler http.Handler) error {
	srv := &http.Server{
		Addr:              addr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("HTTP 服务: %w", err)
	}
	return nil
}
