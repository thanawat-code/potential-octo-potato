package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/thanawat-code/potential-octo-potato/internal/config"
	"github.com/thanawat-code/potential-octo-potato/internal/db"
	"github.com/thanawat-code/potential-octo-potato/internal/httpserver"
	"github.com/thanawat-code/potential-octo-potato/internal/seed"
)

func main() {
	// 1. Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	// 2. Initialize database
	dbClient, err := db.NewClient()
	if err != nil {
		log.Fatalf("Database initialization error: %v", err)
	}
	defer dbClient.Disconnect()

	// 3. Run database seeder
	if err := seed.Run(dbClient); err != nil {
		log.Fatalf("Failed to seed database: %v", err)
	}

	// 4. Setup router
	router := httpserver.SetupRouter(cfg, dbClient)

	// 5. Start HTTP server with graceful shutdown
	server := &http.Server{
		Addr:    ":" + cfg.AppPort,
		Handler: router,
	}

	go func() {
		log.Printf("Server is starting on port %s...", cfg.AppPort)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server error: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
