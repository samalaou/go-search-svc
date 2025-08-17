package storage

import (
	"errors"
	"strings"
	"sync"

	"github.com/samalaou/go-search-svc/internal/search"
)

type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]search.Item
}

func NewMemoryStore(seed []search.Item) *MemoryStore {
	m := &MemoryStore{items: map[string]search.Item{}}
	for _, it := range seed {
		m.items[it.ID] = it
	}
	return m
}

func (m *MemoryStore) Get(id string) (search.Item, bool) {
	m.mu.RLock(); defer m.mu.RUnlock()
	it, ok := m.items[id]
	return it, ok
}

func (m *MemoryStore) Add(it search.Item) error {
	if it.ID == "" { return errors.New("id required") }
	m.mu.Lock(); defer m.mu.Unlock()
	m.items[it.ID] = it
	return nil
}

func (m *MemoryStore) Search(q string) []search.Item {
	m.mu.RLock(); defer m.mu.RUnlock()
	if q == "" { // return all
		out := make([]search.Item, 0, len(m.items))
		for _, v := range m.items { out = append(out, v) }
		return out
	}
	q = strings.ToLower(q)
	var out []search.Item
	for _, it := range m.items {
		if strings.Contains(strings.ToLower(it.Title), q) {
			out = append(out, it)
			continue
		}
		for _, t := range it.Tags {
			if strings.Contains(strings.ToLower(t), q) {
				out = append(out, it); break
			}
		}
	}
	return out
}
