package storage

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

type Store struct {
	mu   sync.Mutex
	path string
	Data map[string]interface{}
}

// NewStore loads or creates a state store
func NewStore(path string) (*Store, error) {
	s := &Store{
		path: path,
		Data: make(map[string]interface{}),
	}

	if _, err := os.Stat(path); err == nil {
		// Load existing state
		bytes, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		_ = json.Unmarshal(bytes, &s.Data)
	}

	return s, nil
}

// Save writes state to disk
func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Data["last_updated"] = time.Now().Format(time.RFC3339)

	bytes, err := json.MarshalIndent(s.Data, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(s.path, bytes, 0644)
}

// Exists checks if a key exists
func (s *Store) Exists(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.Data[key]
	return ok
}

// Set records a key
func (s *Store) Set(key string, value interface{}) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.Data[key] = value
}
