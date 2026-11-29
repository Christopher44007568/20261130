package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"virtualmonitor/internal/monitor"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	demo := flag.Bool("demo", false, "render sample frames and exit")
	outDir := flag.String("out", "artifacts/demo", "sample frame output directory")
	flag.Parse()

	if *demo {
		if err := renderDemo(*outDir); err != nil {
			log.Fatal(err)
		}
		return
	}
	if err := serve(*addr); err != nil {
		log.Fatal(err)
	}
}

func serve(addr string) error {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	server := &http.Server{
		Handler:           withDefaultHeaders(newMonitorServer().routes()),
		ReadHeaderTimeout: 5 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	url := "http://" + listener.Addr().String()
	if host, port, splitErr := net.SplitHostPort(listener.Addr().String()); splitErr == nil && (host == "0.0.0.0" || host == "::") {
		url = "http://localhost:" + port
	}
	fmt.Printf("VF Monitor listening at %s\n", url)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	err = server.Serve(listener)
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func withDefaultHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		next.ServeHTTP(w, r)
	})
}

func renderDemo(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	base := monitor.DefaultParams()
	ratio239, err := monitor.ParseAspect("2.39:1")
	if err != nil {
		return err
	}

	raw := monitor.RenderOriginal(base, nil)
	if err := writeSample(filepath.Join(dir, "01_raw.png"), raw); err != nil {
		return err
	}

	lensOne := base
	lensOne.Lens = monitor.LensByID("prime32")
	lensOne.Aspect = ratio239
	lensOne.FocusM = 0.35
	monitorOne := monitor.RenderMonitor(lensOne, nil)
	if err := writeSample(filepath.Join(dir, "02_monitor_lens1_239.png"), monitorOne); err != nil {
		return err
	}

	lensTwo := base
	lensTwo.Lens = monitor.LensByID("prime50")
	lensTwo.FocusM = 3
	monitorTwo := monitor.RenderMonitor(lensTwo, nil)
	if err := writeSample(filepath.Join(dir, "03_monitor_lens2_16x9.png"), monitorTwo); err != nil {
		return err
	}
	if err := writeSample(filepath.Join(dir, "04_snapshot.png"), monitorTwo); err != nil {
		return err
	}
	fmt.Printf("wrote 4 sample frames to %s\n", dir)
	return nil
}

func writeSample(path string, img image.Image) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
	if err := encoder.Encode(file, img); err != nil {
		_ = file.Close()
		return err
	}
	return file.Close()
}
