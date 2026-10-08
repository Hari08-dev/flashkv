package datastore

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestStringCRUD(t *testing.T) {
	s := NewStore()

	if _, ok := s.Get("missing"); ok {
		t.Fatal("expected missing key to return false")
	}

	s.Set("name", "FlashKV")
	val, ok := s.Get("name")
	if !ok || val != "FlashKV" {
		t.Fatalf("got (%q, %v), want (%q, true)", val, ok, "FlashKV")
	}

	if !s.Exists("name") {
		t.Fatal("expected key to exist")
	}

	if !s.Delete("name") {
		t.Fatal("expected Delete to return true")
	}
	if s.Delete("name") {
		t.Fatal("expected second Delete to return false")
	}
	if s.Exists("name") {
		t.Fatal("expected deleted key not to exist")
	}
}

func TestGetVsGetOrCreateSemantics(t *testing.T) {
	s := NewStore()

	list, err := s.GetList("mylist")
	if err != nil || list != nil {
		t.Fatalf("expected (nil, nil) from GetList on missing key, got (%v, %v)", list, err)
	}
	hash, err := s.GetHash("myhash")
	if err != nil || hash != nil {
		t.Fatalf("expected (nil, nil) from GetHash on missing key, got (%v, %v)", hash, err)
	}
	set, err := s.GetSet("myset")
	if err != nil || set != nil {
		t.Fatalf("expected (nil, nil) from GetSet on missing key, got (%v, %v)", set, err)
	}
	zset, err := s.GetZSet("myzset")
	if err != nil || zset != nil {
		t.Fatalf("expected (nil, nil) from GetZSet on missing key, got (%v, %v)", zset, err)
	}

	if s.Len() != 0 {
		t.Fatalf("non-mutating Get* created keys; Len() = %d, want 0", s.Len())
	}

	// Create via GetOrCreate*
	list, err = s.GetOrCreateList("mylist")
	if err != nil || list == nil {
		t.Fatalf("GetOrCreateList failed: %v", err)
	}
	list.RPush("a")
	list.LPush("b")
	if !s.Exists("mylist") {
		t.Fatal("expected Exists to return true for list key")
	}

	// Wrong type error
	if _, err := s.GetHash("mylist"); err != ErrWrongType {
		t.Fatalf("expected ErrWrongType, got %v", err)
	}
	if _, err := s.GetOrCreateSet("mylist"); err != ErrWrongType {
		t.Fatalf("expected ErrWrongType, got %v", err)
	}
}

func TestZSetOperations(t *testing.T) {
	s := NewStore()
	z, err := s.GetOrCreateZSet("scores")
	if err != nil {
		t.Fatalf("GetOrCreateZSet failed: %v", err)
	}

	if !z.Add("alice", 10) {
		t.Fatal("expected Add alice to return true")
	}
	if !z.Add("bob", 20) {
		t.Fatal("expected Add bob to return true")
	}
	if !z.Add("carol", 10) {
		t.Fatal("expected Add carol to return true")
	}
	// Update existing score returns false
	if z.Add("bob", 5) {
		t.Fatal("expected updating bob's score to return false")
	}

	if z.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", z.Len())
	}

	got := z.Range(0, -1)
	want := []string{"bob", "alice", "carol"}
	if len(got) != len(want) {
		t.Fatalf("Range len = %d, want %d", len(got), len(want))
	}
	for i, w := range want {
		if got[i].Member != w {
			t.Fatalf("Range[%d] = %q, want %q", i, got[i].Member, w)
		}
	}

	score, ok := z.Score("bob")
	if !ok || score != 5 {
		t.Fatalf("Score(bob) = (%v, %v), want (5, true)", score, ok)
	}

	if !z.Remove("alice") {
		t.Fatal("expected Remove(alice) to return true")
	}
	if z.Remove("alice") {
		t.Fatal("expected second Remove(alice) to return false")
	}
}

func TestTTLExpiration(t *testing.T) {
	s := NewStore()
	s.Set("temp", "value")

	if ttl := s.TTL("temp"); ttl != -1 {
		t.Fatalf("TTL = %d, want -1", ttl)
	}
	if ttl := s.TTL("missing"); ttl != -2 {
		t.Fatalf("TTL(missing) = %d, want -2", ttl)
	}

	if !s.Expire("temp", 1) {
		t.Fatal("expected Expire to return true")
	}

	// Manually force expiration for fast deterministic test
	s.mu.Lock()
	e := s.data["temp"]
	e.ExpiresAt = time.Now().Add(-time.Second)
	s.data["temp"] = e
	s.mu.Unlock()

	if _, ok := s.Get("temp"); ok {
		t.Fatal("expected expired key to be absent on Get")
	}

	s.Set("sweep", "v")
	s.Expire("sweep", 1)
	s.mu.Lock()
	e = s.data["sweep"]
	e.ExpiresAt = time.Now().Add(-time.Second)
	s.data["sweep"] = e
	s.mu.Unlock()

	s.DeleteExpired()
	if s.Len() != 0 {
		t.Fatalf("expected DeleteExpired to remove key, Len() = %d", s.Len())
	}
}

func TestLRUEviction(t *testing.T) {
	s := NewStoreWithMaxKeys(3)

	s.Set("k1", "v1")
	s.Set("k2", "v2")
	s.Set("k3", "v3")

	// Access k1 so k2 becomes least recently used
	if v, ok := s.Get("k1"); !ok || v != "v1" {
		t.Fatalf("expected k1=v1, got (%q, %v)", v, ok)
	}

	s.Set("k4", "v4")

	if s.Len() != 3 {
		t.Fatalf("Len() = %d, want 3", s.Len())
	}
	if _, ok := s.Get("k2"); ok {
		t.Fatal("expected least recently used key k2 to be evicted")
	}
	for _, k := range []string{"k1", "k3", "k4"} {
		if !s.Exists(k) {
			t.Fatalf("expected key %s to remain", k)
		}
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := NewStoreWithMaxKeys(100)
	var wg sync.WaitGroup

	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				key := fmt.Sprintf("k:%d:%d", id, i%50)
				s.Set(key, fmt.Sprintf("v:%d", i))
				s.Get(key)
				if i%10 == 0 {
					s.Delete(key)
				}
			}
		}(g)
	}

	wg.Wait()
}
