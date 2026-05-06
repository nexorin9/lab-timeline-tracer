package main

import (
	"log"
	"os"

	"lab-timeline-tracer/internal/api"
	"lab-timeline-tracer/internal/config"
	"lab-timeline-tracer/internal/logger"
	"lab-timeline-tracer/internal/store"
)

func main() {
	// Initialize logger
	logger.Init(os.Stdout, "info")

	// Load configuration
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Initialize database
	db, err := store.NewDB(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to open database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := store.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repositories
	scanEventRepo := store.NewScanEventRepo(db)
	anomalyRepo := store.NewAnomalyRepo(db)
	s := store.NewStore(db)

	// Start API server
	server := api.NewServer(cfg, scanEventRepo, anomalyRepo, s, db)
	if err := server.Start(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}