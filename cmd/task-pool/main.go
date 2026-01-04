package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hessamza/task-pool/internal/server"
	"github.com/hessamza/task-pool/internal/task"
)

func main() {
	// Config from flags or env vars
	workers := flag.Int("workers", getEnvInt("WORKERS", 5), "Number of worker goroutines")
	poolSize := flag.Int("pool-size", getEnvInt("POOL_SIZE", 10), "Maximum pool size")
	port := flag.String("port", getEnvString("PORT", "8080"), "Server port")
	flag.Parse()

	log.Printf("Starting task pool system with %d workers and pool size %d", *workers, *poolSize)

	taskStore := task.NewStore()
	taskPool := task.NewPool(*poolSize)

	// Setup graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start workers
	for i := 0; i < *workers; i++ {
		worker := task.NewWorker(i+1, taskPool, taskStore, ctx)
		go worker.Start()
	}

	// Start HTTP server
	apiServer := server.NewServer(taskPool, taskStore)
	srv := &http.Server{
		Addr:    ":" + *port,
		Handler: apiServer,
	}

	go func() {
		log.Printf("Server starting on port %s", *port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for shutdown signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	taskPool.Close()
	cancel()

	// Wait for workers to finish.
	// We use a goroutine + channel pattern here so we can timeout if workers
	// take too long. The 30 second timeout prevents indefinite blocking during shutdown.
	done := make(chan bool)
	go func() {
		taskPool.Wait()
		close(done)
	}()

	// TODO: Make timeout configurable
	select {
	case <-done:
		log.Println("All tasks completed")
	case <-time.After(30 * time.Second):
		log.Println("Timeout waiting for tasks to complete")
	}

	// Shutdown HTTP server
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}

	log.Println("Server stopped")
}

// Get env var or default
func getEnvString(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Get env var as int or default
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		var result int
		if _, err := fmt.Sscanf(value, "%d", &result); err == nil {
			return result
		}
	}
	return defaultValue
}
