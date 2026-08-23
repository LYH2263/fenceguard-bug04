package fenceguard

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// JournalRecord 操作日志记录。
type JournalRecord struct {
	Op       string       `json:"op"`
	Resource string       `json:"resource"`
	Holder   string       `json:"holder"`
	Token    FencingToken `json:"token"`
}

// AppendJournal 追加操作日志。
func AppendJournal(path string, rec JournalRecord) error {
	if path == "" {
		return fmt.Errorf("%w: journal path", ErrInvalid)
	}
	if d := filepath.Dir(path); d != "." {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	b, err := json.Marshal(rec)
	if err != nil {
		return err
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		return err
	}
	return nil
}

// AcquireWithJournal 加锁并写日志。
func (g *Guard) AcquireWithJournal(ctx context.Context, journalPath, resource, holderID string, ttl time.Duration) (*LockGrant, error) {
	grant, err := g.Acquire(ctx, resource, holderID, ttl)
	if err != nil {
		return nil, err
	}
	_ = AppendJournal(journalPath, JournalRecord{
		Op: "acquire", Resource: resource, Holder: holderID, Token: grant.Token,
	})
	return grant, nil
}
