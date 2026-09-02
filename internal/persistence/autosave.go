package persistence

import (
	"context"
	"log"
	"time"

	"github.com/Hari08-dev/flashkv/internal/datastore"
)

type AutoSaver struct {
	store    *datastore.Store
	path     string
	interval time.Duration
}

func NewAutoSaver(store *datastore.Store, path string, interval time.Duration) *AutoSaver {
	return &AutoSaver{
		store:    store,
		path:     path,
		interval: interval,
	}
}

func (a *AutoSaver) Start(ctx context.Context) {
	if a.interval <= 0 || a.path == "" {
		return
	}

	ticker := time.NewTicker(a.interval)
	defer ticker.Stop()

	log.Printf("Auto-saver started (interval: %s, path: %s)\n", a.interval, a.path)

	for {
		select {
		case <-ctx.Done():
			log.Println("Auto-saver stopped")
			return
		case <-ticker.C:
			if err := Save(a.path, a.store); err != nil {
				log.Printf("Auto-save failed: %v\n", err)
			} else {
				log.Printf("Auto-saved snapshot to %s\n", a.path)
			}
		}
	}
}
