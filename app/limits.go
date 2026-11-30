package main

import "errors"

// A server and a room hold no more than this, so that the server cannot run out
// of memory.
const (
	defaultMaxRooms     = 100
	defaultMaxQuestions = 500
)

var (
	errServerFull = errors.New("the server keeps as many rooms as it may")
	errRoomFull   = errors.New("the room has as many questions as it may")
)

// keptRooms counts the rooms that take a place: closed ones do, expired ones do
// not, whether or not they have been removed. The caller holds mu.
func (s *roomStore) keptRooms() int {
	kept := 0
	for _, stored := range s.rooms {
		if !s.expired(stored) {
			kept++
		}
	}
	return kept
}
