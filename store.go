package main

import (
	"crypto/rand"
	"errors"
	"math/big"
	"sync"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

type Store struct {
	mu     sync.RWMutex
	m      map[string]string
	codes  []string
}

func NewStore() *Store {
	return &Store{
		m:     make(map[string]string),
		codes: make([]string, 0),
	}
}

func generateShortCode() (string, error) {
	b := make([]byte, 6)
	for i := range b {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		b[i] = charset[idx.Int64()]
	}
	return string(b), nil
}

func (s *Store) Get(shortCode string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	val, ok := s.m[shortCode]
	return val, ok
}

func (s *Store) Set(shortCode, url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[shortCode] = url
	s.codes = append(s.codes, shortCode)
}

func (s *Store) Delete(shortCode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	delete(s.m, shortCode)

	idx := -1
	for i, code := range s.codes {
		if code == shortCode {
			idx = i
			break
		}
	}

	if idx == -1 {
		return errors.New("short code not found")
	}

	s.codes = append(s.codes[:idx], s.codes[idx+1:]...)
	return nil
}