package main

import (
	"fmt"
	"sync"
)

type StoreProducerFunc func() Storage

type Storage interface {
	Push([]byte) (int, error) // offset, error
	Get(int) ([]byte, error)
}

type MemoryStore struct {
	mu   sync.RWMutex
	data [][]byte
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		data: make([][]byte, 0),
	}
}

// Push adds the given data to the in-memory store.
func (m *MemoryStore) Push(data []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.data = append(m.data, data)
	return len(m.data) - 1, nil
}

// Fetch returns the data at the given index.
func (m *MemoryStore) Get(offset int) ([]byte, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if offset < 0 || len(m.data) <= offset {
		return nil, fmt.Errorf("offset (%d) out of range", offset)
	}

	return m.data[offset], nil
}
