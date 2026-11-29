package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	volume := SyntheticVolume(96, 88, 72)
	server := NewServer(volume)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("CT linked viewer available at http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, server.Routes()); err != nil {
		log.Fatal(err)
	}
}
