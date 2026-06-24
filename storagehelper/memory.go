package storagehelper

import (
	"context"
	"errors"
	"sync"
)

// StorableData defines the interface for data types that can be stored
type StorableData interface {
	Serialize() ([]byte, error)
	Deserialize(data []byte) error
}

// Storage defines the interface for storage operations
type Storage interface {
	Set(ctx context.Context, key string, value StorableData) error
	Get(ctx context.Context, key string, dest StorableData) error
	Delete(ctx context.Context, key string) error
}

type memoryStorage struct {
	mu   sync.RWMutex
	data map[string][]byte
}

// NewMemoryStorage creates a new in-memory storage instance
func NewMemoryStorage() Storage {
	return &memoryStorage{
		data: make(map[string][]byte),
	}
}

// Set stores a value with the given key
func (m *memoryStorage) Set(ctx context.Context, key string, value StorableData) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	serialized, err := value.Serialize()
	if err != nil {
		return err
	}

	m.data[key] = serialized
	return nil
}

// Get retrieves a value by key
func (m *memoryStorage) Get(ctx context.Context, key string, dest StorableData) error {
	m.mu.RLock()
	data, exists := m.data[key]
	if !exists {
		m.mu.RUnlock()
		return errors.New("key not found")
	}

	m.mu.RUnlock()
	return dest.Deserialize(data)
}

// Delete removes a value by key
func (m *memoryStorage) Delete(ctx context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	_, exists := m.data[key]
	if !exists {
		return errors.New("key not found")
	}

	delete(m.data, key)
	return nil
}
