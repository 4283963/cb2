package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"drone-avoidance-gateway/internal/config"
	"drone-avoidance-gateway/internal/grid"
	"drone-avoidance-gateway/internal/handler"
	"drone-avoidance-gateway/internal/service"
	"drone-avoidance-gateway/internal/storage"
)

func main() {
	cfg := config.Load()

	redisClient, err := storage.NewRedisClient(&cfg.Redis)
	if err != nil {
		log.Printf("Warning: Redis connection failed - %v", err)
		log.Println("Continuing without Redis...")
	}
	if redisClient != nil {
		defer redisClient.Close()
	}

	mongoClient, err := storage.NewMongoClient(&cfg.MongoDB)
	if err != nil {
		log.Printf("Warning: MongoDB connection failed - %v", err)
		log.Println("Continuing without MongoDB...")
	}
	if mongoClient != nil {
		defer mongoClient.Close()
	}

	grid3D := grid.NewGrid3D(&cfg.Collision)
	collisionService := service.NewCollisionService(&cfg.Collision, grid3D, redisClient, mongoClient)
	telemetryHandler := handler.NewTelemetryHandler(collisionService)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/drone/telemetry", telemetryHandler.HandleTelemetry)
	mux.HandleFunc("/api/v1/status", telemetryHandler.HandleStatus)
	mux.HandleFunc("/api/v1/alerts", telemetryHandler.HandleAlerts)

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintf(w, "OK")
	})

	server := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	go func() {
		ticker := time.NewTicker(1 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			collisionService.ClearOldAlerts(5 * time.Minute)
		}
	}()

	go func() {
		log.Printf("Drone Avoidance Gateway starting on port %s...", cfg.Server.Port)
		log.Printf("Safety distance: %.1f meters", cfg.Collision.SafetyDistanceMeters)
		log.Printf("Grid cell size: %.1f meters", cfg.Collision.GridCellSizeMeters)

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited properly")
}
