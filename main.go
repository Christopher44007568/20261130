package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"
)

//go:embed index.html static/*
var webFiles embed.FS

type application struct {
	scene    scene
	template *template.Template
}

func newApplication() (*application, error) {
	s := buildScene()
	if err := validateScene(s); err != nil {
		return nil, fmt.Errorf("invalid scene data: %w", err)
	}
	tmpl, err := template.New("index.html").Funcs(template.FuncMap{
		"percentWidth": func(total, index int) int {
			if total == 0 {
				return 0
			}
			return index * 100 / total
		},
	}).ParseFS(webFiles, "index.html")
	if err != nil {
		return nil, fmt.Errorf("parse template: %w", err)
	}
	return &application{scene: s, template: tmpl}, nil
}

func (a *application) routes() http.Handler {
	mux := http.NewServeMux()
	staticFS, err := fs.Sub(webFiles, "static")
	if err != nil {
		panic(err)
	}
	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))
	mux.HandleFunc("/api/scene", a.handleSceneJSON)
	mux.HandleFunc("/", a.handleIndex)
	return logRequests(mux)
}

func (a *application) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := a.template.Execute(w, a.scene); err != nil {
		log.Printf("render page: %v", err)
	}
}

func (a *application) handleSceneJSON(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(a.scene); err != nil {
		log.Printf("encode scene: %v", err)
	}
}

func logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
	})
}

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	flag.Parse()

	app, err := newApplication()
	if err != nil {
		log.Fatal(err)
	}

	server := &http.Server{
		Addr:              *addr,
		Handler:           app.routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	displayAddr := *addr
	if strings.HasPrefix(displayAddr, ":") {
		displayAddr = "localhost" + displayAddr
	}
	log.Printf("previz review listening on http://%s", displayAddr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
