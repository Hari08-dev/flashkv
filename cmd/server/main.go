package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/Hari08-dev/flashkv/internal/server"
)

func main() {
	addr := ":6379"
	if v := os.Getenv("FLASHKV_ADDR"); v != "" {
		addr = v
	}

	cfg := server.DefaultConfig(addr)

	if v := os.Getenv("FLASHKV_SNAPSHOT_PATH"); v != "" {
		cfg.SnapshotPath = v
	}

	if v := os.Getenv("FLASHKV_AUTOSAVE_INTERVAL"); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			cfg.AutoSaveInterval = d
		} else {
			log.Printf("Invalid FLASHKV_AUTOSAVE_INTERVAL %q, using default %s\n", v, cfg.AutoSaveInterval)
		}
	}

	if v := os.Getenv("FLASHKV_MAX_KEYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			cfg.MaxKeys = n
		} else {
			log.Printf("Invalid FLASHKV_MAX_KEYS %q, using default %d\n", v, cfg.MaxKeys)
		}
	}

	srv := server.NewServerWithConfig(cfg)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	log.Printf("FlashKV server starting on %s...\n", cfg.Address)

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
