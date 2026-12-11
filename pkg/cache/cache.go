package cache

import (
	"context"
	"sync"
	"time"
)

// Store is a cache backend.
type Store interface {
	Get(ctx context.Context, key string) (any, bool, error)
	Set(ctx context.Context, key string, value any, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Has(ctx context.Context, key string) (bool, error)
}

// MemoryStore is an in-memory cache.
type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]item
}

type item struct {
	value   any
	expires time.Time
	hasTTL  bool
}

func NewMemory() *MemoryStore { return &MemoryStore{items: map[string]item{}} }

func (m *MemoryStore) Get(_ context.Context, key string) (any, bool, error) {
	m.mu.RLock()
	it, ok := m.items[key]
	m.mu.RUnlock()
	if !ok {
		return nil, false, nil
	}
	if it.hasTTL && time.Now().After(it.expires) {
		m.mu.Lock()
		delete(m.items, key)
		m.mu.Unlock()
		return nil, false, nil
	}
	return it.value, true, nil
}

func (m *MemoryStore) Set(_ context.Context, key string, value any, ttl time.Duration) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	it := item{value: value}
	if ttl > 0 {
		it.hasTTL = true
		it.expires = time.Now().Add(ttl)
	}
	m.items[key] = it
	return nil
}

func (m *MemoryStore) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.items, key)
	return nil
}

func (m *MemoryStore) Has(ctx context.Context, key string) (bool, error) {
	_, ok, err := m.Get(ctx, key)
	return ok, err
}

// Remember returns cached value or computes and stores it.
func Remember[T any](ctx context.Context, store Store, key string, ttl time.Duration, fn func() (T, error)) (T, error) {
	var zero T
	v, ok, err := store.Get(ctx, key)
	if err != nil {
		return zero, err
	}
	if ok {
		if typed, ok := v.(T); ok {
			return typed, nil
		}
	}
	val, err := fn()
	if err != nil {
		return zero, err
	}
	if err := store.Set(ctx, key, val, ttl); err != nil {
		return zero, err
	}
	return val, nil
}
