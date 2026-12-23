package server

import (
	"sync"
	"time"
)

type ValueType int

const (
	TypeString ValueType = iota
	TypeList
	TypeHash
	TypeSet
)

type Entry struct {
	Type      ValueType
	Val       any
	ExpiresAt time.Time
}

type Store struct {
	mu   sync.RWMutex
	data map[string]Entry
}

func NewStore() *Store {
	return &Store{
		data: make(map[string]Entry),
	}
}

func (s *Store) Get(key string) (Entry, bool) {
	s.mu.RLock()
	entry, ok := s.data[key]
	s.mu.RUnlock()
	if !ok {
		return Entry{}, false
	}
	if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
		s.mu.Lock()
		current, exists := s.data[key]
		if exists {
			if !entry.ExpiresAt.IsZero() && time.Now().After(entry.ExpiresAt) {
				delete(s.data, key)
				s.mu.Unlock()
				return Entry{}, false
			}
			s.mu.Unlock()
			return current, true
		}
		return Entry{}, false

	}
	return entry, true
}

func (s *Store) Set(key string, entry Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = entry
}

func (s *Store) Delete(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.data[key]
	delete(s.data, key)
	return exists
}
