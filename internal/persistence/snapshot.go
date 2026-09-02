package persistence

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/Hari08-dev/flashkv/internal/datastore"
)

type Snapshot struct {
	Data map[string]datastore.Entry `json:"data"`
}

func Save(path string, store *datastore.Store) error {

	dir := filepath.Dir(path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return err
		}
	}

	snapshot := Snapshot{
		Data: store.Export(),
	}

	bytes, err := json.MarshalIndent(snapshot, "", "    ")
	if err != nil {
		return err
	}

	tmpPath := path + ".tmp"
	if err := os.WriteFile(tmpPath, bytes, 0644); err != nil {
		return err
	}

	return os.Rename(tmpPath, path)
}

func Load(path string, store *datastore.Store) error {

	bytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}

	var snapshot Snapshot

	if err := json.Unmarshal(bytes, &snapshot); err != nil {
		return err
	}

	if snapshot.Data == nil {
		snapshot.Data = make(map[string]datastore.Entry)
	}

	store.Import(snapshot.Data)

	return nil
}
