package store

import (
	"context"
	"sync"
	"time"
)

// Memory is an in-process Store, used by tests and local runs without Redis.
type Memory struct {
	mu      sync.Mutex
	nextID  int64
	entries []Entry // oldest first
	now     func() time.Time
}

// NewMemory returns an empty Memory store.
func NewMemory() *Memory { return &Memory{now: time.Now} }

func (m *Memory) Add(_ context.Context, e Entry) (Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.nextID++
	e.ID = m.nextID
	e.CreatedAt = m.now().UTC()
	m.entries = append(m.entries, e)
	return e, nil
}

func (m *Memory) Delete(_ context.Context, id int64) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for i, e := range m.entries {
		if e.ID == id {
			m.entries = append(m.entries[:i], m.entries[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (m *Memory) List(_ context.Context, limit int) ([]Entry, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := []Entry{}
	for i := len(m.entries) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, m.entries[i])
	}
	return out, nil
}

func (m *Memory) Ping(context.Context) error { return nil }
