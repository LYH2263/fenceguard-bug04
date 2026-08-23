package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

type LockRecord struct {
	Resource     string    `json:"resource"`
	State        string    `json:"state"`
	Epoch        uint64    `json:"epoch"`
	HolderID     string    `json:"holder_id"`
	GlobalSeq    uint64    `json:"global_seq"`
	ExpiresAt    time.Time `json:"expires_at"`
	AcquireCount int64     `json:"acquire_count"`
	RenewCount   int64     `json:"renew_count"`
}

type Store interface {
	PutLock(LockRecord) error
	Close() error
}

type dirStore struct {
	root string
}

func OpenDir(root string) (Store, error) {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return nil, err
	}
	return &dirStore{root: root}, nil
}

func (d *dirStore) PutLock(rec LockRecord) error {
	if rec.Resource == "" {
		return nil
	}
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	name := filepath.Join(d.root, "lock-"+rec.Resource+".json")
	tmp := name + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, name)
}

func (d *dirStore) Close() error { return nil }
