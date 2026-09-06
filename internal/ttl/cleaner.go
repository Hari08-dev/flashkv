package ttl

import (
	"context"
	"log"
	"time"

	"github.com/Hari08-dev/flashkv/internal/datastore"
)

type Cleaner struct {
	store    *datastore.Store
	interval time.Duration
}

func New(store *datastore.Store, interval time.Duration) *Cleaner {
	return &Cleaner{
		store:    store,
		interval: interval,
	}
}

func (c *Cleaner) Start() {
	c.StartContext(context.Background())
}

func (c *Cleaner) StartContext(ctx context.Context) {

	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	log.Println("TTL cleaner started")

	for {
		select {
		case <-ctx.Done():
			log.Println("TTL cleaner stopped")
			return
		case <-ticker.C:
			c.store.DeleteExpired()
		}
	}
}
