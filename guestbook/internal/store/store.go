// Package store holds guestbook entries.
package store

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned when an entry does not exist.
var ErrNotFound = errors.New("entry not found")

// Entry is one guestbook message.
type Entry struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}

// Store keeps entries, newest first.
type Store interface {
	// Add stores e, assigning its ID and CreatedAt, and returns the stored entry.
	Add(ctx context.Context, e Entry) (Entry, error)
	// List returns up to limit entries, newest first.
	List(ctx context.Context, limit int) ([]Entry, error)
	// Delete removes the entry with id, returning ErrNotFound if it does not exist.
	Delete(ctx context.Context, id int64) error
	// Ping reports whether the store is reachable.
	Ping(ctx context.Context) error
}
