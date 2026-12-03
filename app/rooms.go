package main

import (
	"encoding/hex"
	"errors"
	"io"
	"sync"
	"time"
)

const (
	roomCodeLength      = 6
	roomCodeAlphabet    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	participantTokenLen = 16
)

var (
	errRoomNotFound    = errors.New("room not found")
	errNotAParticipant = errors.New("not a participant of this room")
)

type room struct {
	code         string
	createdAt    time.Time
	participants map[string]bool
}

// roomSnapshot is what one participant may read about a room.
type roomSnapshot struct {
	code         string
	participants int
}

// roomStore keeps every room in memory (ADR 0007). Each method is one locked
// read-decide-write, so a rule such as a capacity limit stays race-free.
type roomStore struct {
	random io.Reader
	now    func() time.Time
	mu     sync.Mutex
	rooms  map[string]*room
}

func newRoomStore(random io.Reader, now func() time.Time) *roomStore {
	return &roomStore{random: random, now: now, rooms: map[string]*room{}}
}

// create opens a room whose first participant is the host.
func (s *roomStore) create() (code, token string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	code, token = s.unusedCode(), s.newToken()
	s.rooms[code] = &room{code: code, createdAt: s.now(), participants: map[string]bool{token: true}}
	return code, token
}

func (s *roomStore) join(code string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rooms[code]
	if !ok {
		return "", errRoomNotFound
	}
	token := s.newToken()
	r.participants[token] = true
	return token, nil
}

func (s *roomStore) room(code, token string) (roomSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.rooms[code]
	if !ok {
		return roomSnapshot{}, errRoomNotFound
	}
	if !r.participants[token] {
		return roomSnapshot{}, errNotAParticipant
	}
	return roomSnapshot{code: r.code, participants: len(r.participants)}, nil
}

func (s *roomStore) unusedCode() string {
	for {
		code := s.drawCode()
		if _, taken := s.rooms[code]; !taken {
			return code
		}
	}
}

func (s *roomStore) drawCode() string {
	raw := s.randomBytes(roomCodeLength)
	code := make([]byte, roomCodeLength)
	for i, b := range raw {
		code[i] = roomCodeAlphabet[int(b)%len(roomCodeAlphabet)]
	}
	return string(code)
}

func (s *roomStore) newToken() string {
	return hex.EncodeToString(s.randomBytes(participantTokenLen))
}

// randomBytes panics when the random source fails: crypto/rand never does,
// and a room without a code or token cannot exist.
func (s *roomStore) randomBytes(n int) []byte {
	raw := make([]byte, n)
	if _, err := io.ReadFull(s.random, raw); err != nil {
		panic("reading the random source: " + err.Error())
	}
	return raw
}
