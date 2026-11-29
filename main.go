package main

import (
	"context"
	"embed"
	"encoding/json"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

//go:embed web
var webFiles embed.FS

type server struct {
	volume *Volume
	cache  *renderCache
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	volume := NewVolume(20261130)
	app := &server{
		volume: volume,
		cache:  newRenderCache(96),
	}

	assets, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(assets)))
	mux.HandleFunc("/api/meta", app.handleMeta)
	mux.HandleFunc("/api/render", app.handleRender)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok\n"))
	})

	httpServer := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("volume explorer listening on http://localhost%s", *addr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpServer.Shutdown(ctx)
}

func (s *server) handleMeta(w http.ResponseWriter, _ *http.Request) {
	payload := struct {
		Width       int            `json:"width"`
		Height      int            `json:"height"`
		Depth       int            `json:"depth"`
		FieldWidth  float64        `json:"fieldWidthUm"`
		PixelSize   float64        `json:"pixelSizeUm"`
		ZStep       float64        `json:"zStepUm"`
		Hotspots    []Hotspot      `json:"hotspots"`
		DefaultView map[string]any `json:"defaultView"`
	}{
		Width:      s.volume.Width,
		Height:     s.volume.Height,
		Depth:      s.volume.Depth,
		FieldWidth: s.volume.FieldWidthUM,
		PixelSize:  s.volume.PixelSizeUM,
		ZStep:      s.volume.ZStepUM,
		Hotspots:   s.volume.Hotspots,
		DefaultView: map[string]any{
			"zoom": 3.6,
			"x":    0.545,
			"y":    0.455,
		},
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(payload)
}
