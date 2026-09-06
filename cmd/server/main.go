package main

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/Hari08-dev/flashkv/internal/server"
)

func main() {
	srv := server.NewServer(":6379")

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Println("FlashKV server starting on port 6379...")

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Start()
	}()

	select {
	case err := <-errCh:
		if err != nil {
			log.Fatal(err)
		}
	case <-ctx.Done():
		log.Println("Shutdown signal received")
		if err := srv.Shutdown(); err != nil {
			log.Printf("Shutdown completed with error: %v\n", err)
		}
	}
}
