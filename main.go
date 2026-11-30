package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/KemingHe/bootdev-learn-http-servers/internal/database"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq" // Not directly used, for side effects only
)

func main() {
	// Channel to listen for OS signals
	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, os.Interrupt, syscall.SIGTERM)

	// Load env (kept flexible as prod may not use .env file)
	if err := godotenv.Load(); err != nil {
		log.Fatalf("Warning: error loading .env file: %v", err)
	}
	log.Println("Successfully loaded .env file")

	// DB setup
	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL environment variable is not set; check your .env file")
	}
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Invalid database connection string: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	log.Println("Successfully connected to database")
	dbQueries := database.New(db)
	defer func() {
		log.Println("Closing database connection...")
		db.Close()
	}()

	// Server constants
	const defaultPlatform = "dev"
	const contentPref = "/app"
	const contentRoot = "."
	const adminPref = "/admin"
	const apiPref = "/api"
	const port = "8080"

	platform := os.Getenv("PLATFORM")
	if platform == "" {
		log.Println("PLATFORM environment variable is not set; using default")
		platform = defaultPlatform
	}
	apiCfg := apiConfig{
		platform:       platform,
		dbQueries:      dbQueries,
		fileserverHits: atomic.Int32{},
	}

	sMux := http.NewServeMux()

	// Content
	sMux.Handle(
		contentPref+"/",
		apiCfg.middlewareMitricsInc(fileServeHandler(contentPref, contentRoot)),
	)

	// Admin
	sMux.HandleFunc("GET "+adminPref+"/metrics", apiCfg.handleMetricsLookup)
	sMux.HandleFunc("POST "+adminPref+"/reset", apiCfg.handleMetricsReset)

	// API
	sMux.HandleFunc("GET "+apiPref+"/healthz", handleReadiness)
	sMux.HandleFunc("POST "+apiPref+"/validate_chirp", handleValidation)

	// Server
	serv := &http.Server{
		Addr:    ":" + port,
		Handler: sMux,
	}

	// Start server in background goroutine
	go func() {
		log.Printf("Serving files from %s on port %s", contentRoot, port)
		err := serv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Block until SIGINT (Ctrl+C) or SIGTERM is received
	<-stopCh
	log.Printf("Shutting down server on port %s...", port)

	// Allow existing active requests 5 seconds to complete
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := serv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	// main() returns here, executing all deferred functions
}
