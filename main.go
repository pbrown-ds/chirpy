package main

import (
	"fmt"
	"net/http"
	"os"
	"sync/atomic"
)

type apiConfig struct {
	fileserverHits atomic.Int32
}

func main() {
	servemux := http.NewServeMux()

	cfg := &apiConfig{}

	fileServer := http.FileServer(http.Dir("."))

	// Update fileserver path
	servemux.Handle(
		"/app/",
		cfg.middlewareMetricsInc(
			http.StripPrefix("/app", fileServer),
		),
	)

	// Add the readiness endpoint
	servemux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Register handler that writes the number of requrests that have been counted as plain text
	servemux.HandleFunc("/metrics", cfg.handlerMetrics)

	// Register handler that resets the hits counter back to 0
	servemux.HandleFunc("/reset", cfg.handlerReset)

	// Set server parameters
	server := http.Server{
		Addr:    ":8080",
		Handler: servemux,
	}

	// Start server and listen for requests
	err := server.ListenAndServe()
	if err != nil {
		fmt.Printf("Error at ListenAndServe: %v\n", err)
		os.Exit(1)
	}
}
