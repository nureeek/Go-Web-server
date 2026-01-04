package main

import (
	"Assignment2/internal/server"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	srv := server.NewServer()

	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	httpServer := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	shutdownChan := make(chan os.Signal, 1)
	signal.Notify(shutdownChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Println("Server starting on http://localhost:8080")
		log.Println("Available endpoints:")
		log.Println("  POST   /data")
		log.Println("  GET    /data")
		log.Println("  GET    /data/{key}")
		log.Println("  DELETE /data/{key}")
		log.Println("  GET    /stats")
		log.Println("\nPress Ctrl+C to stop the server")

		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Server failed:", err)
		}
	}()

	sig := <-shutdownChan
	log.Printf("Received signal: %v. Starting graceful shutdown...", sig)

	srv.Stop()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("HTTP server shutdown error: %v", err)
	} else {
		log.Println("HTTP server stopped gracefully")
	}

	log.Println("Server shutdown complete")
}
