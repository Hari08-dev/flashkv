package persistence

import (
	"path/filepath"
	"testing"

	"github.com/Hari08-dev/flashkv/internal/datastore"
)

func TestSnapshotSaveAndLoadAllTypes(t *testing.T) {
	src := datastore.NewStore()
	src.Set("str", "hello")

	list, _ := src.GetOrCreateList("lst")
	list.RPush("one")
	list.RPush("two")

	hash, _ := src.GetOrCreateHash("hsh")
	hash.Set("field", "val")

	set, _ := src.GetOrCreateSet("st")
	set.Add("m1")
	set.Add("m2")

	zset, _ := src.GetOrCreateZSet("zs")
	zset.Add("alice", 10.5)
	zset.Add("bob", 3.2)

	path := filepath.Join(t.TempDir(), "nested", "dump.json")
	if err := Save(path, src); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	dst := datastore.NewStore()
	if err := Load(path, dst); err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if v, ok := dst.Get("str"); !ok || v != "hello" {
		t.Fatalf("string round-trip failed: (%q, %v)", v, ok)
	}

	loadedList, err := dst.GetList("lst")
	if err != nil || loadedList == nil || loadedList.Len() != 2 {
		t.Fatalf("list round-trip failed: (%v, %v)", loadedList, err)
	}

	loadedHash, err := dst.GetHash("hsh")
	if err != nil || loadedHash == nil {
		t.Fatalf("hash round-trip failed: (%v, %v)", loadedHash, err)
	}
	if hv, ok := loadedHash.Get("field"); !ok || hv != "val" {
		t.Fatalf("hash field mismatch: (%q, %v)", hv, ok)
	}

	loadedSet, err := dst.GetSet("st")
	if err != nil || loadedSet == nil || loadedSet.Len() != 2 || !loadedSet.Contains("m1") {
		t.Fatalf("set round-trip failed: (%v, %v)", loadedSet, err)
	}

	loadedZSet, err := dst.GetZSet("zs")
	if err != nil || loadedZSet == nil || loadedZSet.Len() != 2 {
		t.Fatalf("zset round-trip failed: (%v, %v)", loadedZSet, err)
	}
	rng := loadedZSet.Range(0, -1)
	if rng[0].Member != "bob" || rng[1].Member != "alice" {
		t.Fatalf("zset order mismatch: %+v", rng)
	}
}
