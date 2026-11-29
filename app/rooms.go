package main

import (
	"crypto/rand"
	"strings"
	"sync"
)

const roomCodeLength = 6

type room struct {
	code         string
	presenterKey string
}

// roomStore owns every room of one server instance and is safe for concurrent
// requests.
type roomStore struct {
	mu      sync.Mutex
	rooms   map[string]room
	newCode func() string
}

func newRoomStore() *roomStore {
	return &roomStore{rooms: map[string]room{}, newCode: randomRoomCode}
}

func randomRoomCode() string {
	return rand.Text()[:roomCodeLength]
}

func (s *roomStore) open() room {
	s.mu.Lock()
	defer s.mu.Unlock()
	code := s.newCode()
	for s.isTaken(code) {
		code = s.newCode()
	}
	opened := room{code: code, presenterKey: rand.Text()}
	s.rooms[code] = opened
	return opened
}

func (s *roomStore) isTaken(code string) bool {
	_, taken := s.rooms[code]
	return taken
}

// find looks a room up by its code, written in either case.
func (s *roomStore) find(code string) (room, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.rooms[strings.ToUpper(code)]
	return found, ok
}
