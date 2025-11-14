package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shenulal/gotasker/internal/config"
	"github.com/shenulal/gotasker/internal/database"
	"github.com/shenulal/gotasker/internal/router"
	"github.com/shenulal/gotasker/internal/task"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("Starting GoTasker server on %s", cfg.GetServerAddress())

	// Initialize database
	db, err := database.NewSQLiteDB(cfg.Database.DSN)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close(db)

	// Seed data if requested
	if os.Getenv("SEED_DATA") == "true" {
		if err := database.SeedData(db); err != nil {
			log.Printf("Warning: Failed to seed data: %v", err)
		}
	}

	// Initialize reminder manager
	reminderManager := task.NewReminderManager()
	reminderManager.Start()
	defer reminderManager.Stop()

	// Initialize repository
	taskRepo := task.NewSQLiteRepository(db)

	// Initialize service
	taskService := task.NewTaskService(taskRepo, reminderManager)

	// Initialize handler
	taskHandler := task.NewHandler(taskService)

	// Setup router
	r := router.New(taskHandler)

	// Create HTTP server
	srv := &http.Server{
		Addr:         cfg.GetServerAddress(),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Server listening on %s", cfg.GetServerAddress())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}

