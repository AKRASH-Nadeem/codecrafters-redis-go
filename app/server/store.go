package server

import (
	"fmt"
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
	if entry.ExpiresAt.IsZero() || !time.Now().After(entry.ExpiresAt) {
		return entry, true
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	current, exists := s.data[key]
	if !exists {
		return Entry{}, false
	}

	if !current.ExpiresAt.IsZero() && time.Now().After(current.ExpiresAt) {
		delete(s.data, key)
		return Entry{}, false
	}

	return current, true
}

func (s *Store) Set(key string, entry Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[key] = entry
}

func (s *Store) Delete(keys ...string) uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := time.Now()
	var deleted uint64

	for _, key := range keys {
		entry, exists := s.data[key]

		if !exists {
			continue
		}

		delete(s.data, key)

		if entry.ExpiresAt.IsZero() || !now.After(entry.ExpiresAt) {
			deleted++
		}

	}
	return deleted
}

func (s *Store) Push(key string, elements [][]byte, left bool, onlyIfExists bool) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var entry Entry
	var exists bool

	entry, exists = s.data[key]

	if !exists {
		if onlyIfExists {
			return 0, nil
		}
		entry = Entry{
			Type: TypeList,
			Val:  make([][]byte, 0, len(elements)),
		}
	} else if entry.Type != TypeList {
		return 0, fmt.Errorf("WRONGTYPE Operation against a key holding the wrong kind of value")
	}
	list, ok := entry.Val.([][]byte)
	if !ok {
		return 0, fmt.Errorf("WRONGTYPE Operation against a key holding the wrong kind of value")
	}
	if left {
		newlist := make([][]byte, len(elements)+len(list))
		for i, el := range elements {
			newlist[len(elements)-1-i] = el
		}
		copy(newlist[len(elements):], list)
		list = newlist
	} else {
		list = append(list, elements...)
	}

	entry.Val = list
	s.data[key] = entry
	return len(list), nil
}

func (s *Store) LRange(key string, start int, stop int) ([][]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	entry, exists := s.data[key]
	if !exists {
		return [][]byte{}, nil
	}
	if entry.Type != TypeList {
		return nil, fmt.Errorf("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	list, ok := entry.Val.([][]byte)
	if !ok {
		return nil, fmt.Errorf("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	length := len(list)

	if length == 0 {
		return [][]byte{}, nil
	}

	if start < 0 {
		start = length + start
	}
	if stop < 0 {
		stop = length + stop
	}

	if start < 0 {
		start = 0
	}
	if stop >= length {
		stop = length - 1
	}
	if start > stop || start >= length {
		return [][]byte{}, nil
	}
	results := make([][]byte, stop-start+1)

	copy(results, list[start:stop+1])
	return results, nil
}

func (s *Store) LLen(key string) (int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, exists := s.data[key]
	if !exists {
		return 0, nil
	} else if entry.Type != TypeList {
		return 0, fmt.Errorf("WRONGTYPE Operation against a key holding the wrong kind of value")
	}
	length := len(entry.Val.([][]byte))
	return length, nil
}

func (s *Store) LPop(key string, noOfElements int) ([][]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, exists := s.data[key]

	if !exists {
		return [][]byte{}, nil
	} else if entry.Type != TypeList {
		return nil, fmt.Errorf("WRONGTYPE Operation against a key holding the wrong kind of value")
	}

	list := entry.Val.([][]byte)
	var removed [][]byte
	if len(list) > 0 && noOfElements > 0 {
		removed = list[:noOfElements]
		list = list[noOfElements:]
	} else {
		return [][]byte{}, nil
	}
	entry.Val = list
	fmt.Println("Entry : ", entry)
	s.data[key] = entry
	return removed, nil

}
