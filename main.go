package main

import (
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"time"
)

//go:embed web/*
var webAssets embed.FS

func webHandler() http.Handler {
	root, err := fs.Sub(webAssets, "web")
	if err != nil {
		panic(err)
	}
	files := http.FileServer(http.FS(root))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	log.Print("building HDR environment and roughness chain")
	started := time.Now()
	app, err := buildApplication()
	if err != nil {
		log.Fatalf("build scene: %v", err)
	}
	log.Printf("scene ready in %s: card %.4f, alignment %+.2f EV, %d HDR layers",
		time.Since(started).Round(time.Millisecond),
		app.grayValue,
		app.info.Capture.EV,
		len(app.layers),
	)
	server := &http.Server{
		Addr:              *addr,
		Handler:           app.handler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	host := *addr
	if len(host) > 0 && host[0] == ':' {
		host = "localhost" + host
	}
	fmt.Printf("Lightstage running at http://%s\n", host)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
