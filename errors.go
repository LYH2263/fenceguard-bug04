package fenceguard

import "errors"

var (
	ErrClosed      = errors.New("fenceguard: closed")
	ErrNotFound    = errors.New("fenceguard: not found")
	ErrInvalid     = errors.New("fenceguard: invalid argument")
	ErrHeld        = errors.New("fenceguard: lock held")
	ErrNotHeld     = errors.New("fenceguard: lock not held")
	ErrStaleHolder = errors.New("fenceguard: stale holder")
	ErrStaleToken  = errors.New("fenceguard: stale token")
	ErrExpired     = errors.New("fenceguard: lease expired")
	ErrEpoch       = errors.New("fenceguard: epoch mismatch")
	ErrRenewDenied = errors.New("fenceguard: renew denied")
	ErrFenceReject = errors.New("fenceguard: fence rejected")
)
