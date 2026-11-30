package main

import _ "github.com/lib/pq" // Not directly used, for side effects only

import (
	"database/sql"
	"log"
	"net/http"
	"os"
	"sync/atomic"

	"github.com/KemingHe/bootdev-learn-http-servers/internal/database"
	"github.com/joho/godotenv"
)

func main() {
	// Load env
	godotenv.Load()

	// DB setup
	dbURL := os.Getenv("DB_URL")
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatalf("Error connecting to database: %s", err)
	}
	dbQueries := database.New(db)

	// Server constants
	const contentPref = "/app"
	const contentRoot = "."
	const adminPref = "/admin"
	const apiPref = "/api"
	const port = "8080"

	apiCfg := apiConfig{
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

	serv := &http.Server{
		Addr:    ":" + port,
		Handler: sMux,
	}

	log.Printf("Serving files from %s on port %s", contentRoot, port)
	log.Fatal(serv.ListenAndServe()) // Start server
}
