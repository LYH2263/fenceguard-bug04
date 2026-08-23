package fenceguard

import "time"

func newHolder(id string, tok FencingToken, now, expires time.Time) *Holder {
	return &Holder{
		ID:         id,
		Token:      tok,
		AcquiredAt: now,
		ExpiresAt:  expires,
	}
}

func (h *Holder) expired(now time.Time) bool {
	if h == nil {
		return true
	}
	return !now.Before(h.ExpiresAt)
}

func (h *Holder) matches(id string, tok FencingToken) bool {
	if h == nil {
		return false
	}
	if h.ID != id {
		return false
	}
	return h.Token.GlobalSeq == tok.GlobalSeq && h.Token.Epoch == tok.Epoch
}

func cloneHolder(h *Holder) *Holder {
	if h == nil {
		return nil
	}
	cp := *h
	return &cp
}
