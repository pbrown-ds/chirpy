package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/pbrown-ds/chirpy/internal/database"
)

type apiConfig struct {
	fileserverHits atomic.Int32
	db             *database.Queries
	platform       string
	secret         string
	polka_key      string
}

type User struct {
	ID          uuid.UUID `json:"id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	Email       string    `json:"email"`
	IsChirpyRed bool      `json:"is_chirpy_red"`
}

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func main() {
	// Loads the .env file into the environment variables.
	godotenv.Load()
	dbURL := os.Getenv("DB_URL")
	platform := os.Getenv("PLATFORM")
	// log.Println("platform:", platform)
	secret := os.Getenv("SECRET")
	polka_key := os.Getenv("POLKA_KEY")

	// Opens connection to database
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error at opening database connection: %v\n", err)
	}

	// Use SQLC generated database package to create a new *database.Queries, and store it in your apiConfig struct so that handlers can access it
	dbQueries := database.New(db)

	servemux := http.NewServeMux()

	// Read in configuration variables from .env
	cfg := &apiConfig{
		db:        dbQueries,
		platform:  platform,
		secret:    secret,
		polka_key: polka_key,
	}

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
	// servemux.HandleFunc("POST /api/validate_chirp", cfg.handlerChirpsValidate)

	// Add the endpoint for creating users, accepts POST requests
	servemux.HandleFunc("POST /api/users", cfg.handlerCreateUser)

	// Add the endpoint for users to update their email and password
	servemux.HandleFunc("PUT /api/users", cfg.handlerUpdateUser)

	// Add the endpoint for creating chirps
	servemux.HandleFunc("POST /api/chirps", cfg.handlerCreateChirp)

	// Add the endpoint that reutnrs all chirps in the database
	servemux.HandleFunc("GET /api/chirps", cfg.handlerGetChirps)

	// Add the endpoint for getting a single chirp by its ID, which is passed in as a parameter
	servemux.HandleFunc("GET /api/chirps/{chirpID}", cfg.handlerGetChirp)

	// Add the endpoint for deleting a chirp by its chirpID
	servemux.HandleFunc("DELETE /api/chirps/{chirpID}", cfg.handlerDeleteChirp)

	// Add the endpoint for users to login
	servemux.HandleFunc("POST /api/login", cfg.handlerLogin)

	// Add the endpoint to refresh the refresh tokens
	servemux.HandleFunc("POST /api/refresh", cfg.handlerRefresh)

	// Add the endpoint to revoke refresh tokens
	servemux.HandleFunc("POST /api/revoke", cfg.handlerRevoke)

	// Add the endpoint to upgrade users to ChirpyRed through Polka webhook
	servemux.HandleFunc("POST /api/polka/webhooks", cfg.handlerPolkaWebhook)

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
