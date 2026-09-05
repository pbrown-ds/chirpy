package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/pbrown-ds/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
}

func main() {
	// Loads the .env file into the environment variables.
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")

	// Opens connection to database
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error at opening database connection: %v\n", err)
	}

	// Use SQLC generated database package to create a new *database.Queries, and store it in your apiConfig struct so that handlers can access it
	dbQueries := database.New(db)

	servemux := http.NewServeMux()

	cfg := &apiConfig{db: dbQueries}

	fileServer := http.FileServer(http.Dir("."))

	// Update website fileserver path
	servemux.Handle(
		"/app/",
		cfg.middlewareMetricsInc(
			http.StripPrefix("/app", fileServer),
		),
	)

	// Add the readiness endpoint
	servemux.HandleFunc("GET /api/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Register handler that writes the number of requrests that have been counted as plain text
	servemux.HandleFunc("GET /admin/metrics", cfg.handlerMetrics)

	// Register handler that resets the hits counter back to 0
	servemux.HandleFunc("POST /admin/reset", cfg.handlerReset)

	// Add the endpoint for validating Chirps, accepts POST requests
	servemux.HandleFunc("POST /api/validate_chirp", cfg.handlerChirpsValidate)

	// Set server parameters
	server := http.Server{
		Addr:    ":8080",
		Handler: servemux,
	}

	// Start server and listen for requests
	err = server.ListenAndServe()
	if err != nil {
		fmt.Printf("Error at ListenAndServe: %v\n", err)
		os.Exit(1)
	}
}
