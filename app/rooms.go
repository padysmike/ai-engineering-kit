package main

import (
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
)

const roomCodeLength = 6

var (
	errRoomNotFound      = errors.New("no room has this code")
	errRoomClosed        = errors.New("the room is closed")
	errPresenterKeyUnset = errors.New("no presenter key was sent")
	errPresenterKeyWrong = errors.New("the key is not the room's presenter key")
)

type room struct {
	code         string
	presenterKey string
	closed       bool
}

type storedRoom struct {
	room
	questions []question
}

// roomStore owns every room of one server instance and is safe for concurrent
// requests.
type roomStore struct {
	mu      sync.Mutex
	rooms   map[string]*storedRoom
	newCode func() string
}

func newRoomStore() *roomStore {
	return &roomStore{rooms: map[string]*storedRoom{}, newCode: randomRoomCode}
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
	s.rooms[code] = &storedRoom{room: opened}
	return opened
}

func (s *roomStore) isTaken(code string) bool {
	_, taken := s.rooms[code]
	return taken
}

// lookUp finds a room by its code, written in either case. The caller holds mu.
func (s *roomStore) lookUp(code string) (*storedRoom, bool) {
	found, ok := s.rooms[strings.ToUpper(code)]
	return found, ok
}

func (s *roomStore) find(code string) (room, bool) {
	found, ok := s.snapshot(code)
	return found.room, ok
}

// snapshot copies a room and its questions, so the caller can read them while
// the room changes.
func (s *roomStore) snapshot(code string) (storedRoom, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.lookUp(code)
	if !ok {
		return storedRoom{}, false
	}
	return storedRoom{room: found.room, questions: slices.Clone(found.questions)}, true
}

func (s *roomStore) addQuestion(code, text string) (question, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.lookUp(code)
	if !ok {
		return question{}, errRoomNotFound
	}
	if found.closed {
		return question{}, errRoomClosed
	}
	added := question{id: strconv.Itoa(len(found.questions) + 1), text: text}
	found.questions = append(found.questions, added)
	return added, nil
}

// closeRoom closes a room for good. Closing a closed room changes nothing.
func (s *roomStore) closeRoom(code, presenterKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, err := s.presented(code, presenterKey)
	if err != nil {
		return err
	}
	found.closed = true
	return nil
}

// presented finds a room for an action that needs its presenter key. The caller
// holds mu.
func (s *roomStore) presented(code, presenterKey string) (*storedRoom, error) {
	found, ok := s.lookUp(code)
	switch {
	case !ok:
		return nil, errRoomNotFound
	case presenterKey == "":
		return nil, errPresenterKeyUnset
	case subtle.ConstantTimeCompare([]byte(presenterKey), []byte(found.presenterKey)) != 1:
		return nil, errPresenterKeyWrong
	}
	return found, nil
}
