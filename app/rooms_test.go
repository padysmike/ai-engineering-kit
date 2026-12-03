package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
)

var (
	roomCodeShape         = regexp.MustCompile(`^[A-Z0-9]{6}$`)
	participantTokenShape = regexp.MustCompile(`^[0-9a-f]{32}$`)
	fixedNow              = time.Date(2026, 12, 3, 13, 0, 0, 0, time.UTC)
)

func newTestRoomStore() *roomStore {
	return newRoomStore(rand.Reader, func() time.Time { return fixedNow })
}

// randomBytesFor returns the bytes a store reads to draw one code from codeBytes
// and then one token.
func randomBytesFor(codeBytes string) []byte {
	return append([]byte(codeBytes), bytes.Repeat([]byte{0xab}, participantTokenLen)...)
}

func TestRoomStore_RoomIsCreated_HostHasCodeAndTokenAndIsTheOnlyParticipant(t *testing.T) {
	store := newTestRoomStore()

	code, token := store.create()

	if !roomCodeShape.MatchString(code) || !participantTokenShape.MatchString(token) {
		t.Fatalf("code %q, token %q: want 6 characters A-Z0-9 and 32 hex digits", code, token)
	}
	snapshot, err := store.room(code, token)
	if err != nil || snapshot != (roomSnapshot{code: code, participants: 1}) {
		t.Errorf("room = %+v, %v; want code %s with 1 participant", snapshot, err, code)
	}
	if got := store.rooms[code].createdAt; !got.Equal(fixedNow) {
		t.Errorf("createdAt = %v, want the clock's %v", got, fixedNow)
	}
}

func TestRoomStore_DrawnCodeIsTaken_AnotherCodeIsDrawn(t *testing.T) {
	random := bytes.NewReader(bytes.Join([][]byte{
		randomBytesFor("\x00\x00\x00\x00\x00\x00"),
		[]byte("\x00\x00\x00\x00\x00\x00"),
		randomBytesFor("\x01\x01\x01\x01\x01\x01"),
	}, nil))
	store := newRoomStore(random, time.Now)
	first, _ := store.create()

	second, _ := store.create()

	if first != "AAAAAA" || second != "BBBBBB" {
		t.Errorf("codes = %q, %q; want AAAAAA, then BBBBBB after the clash", first, second)
	}
}

func TestRoomStore_RandomSourceFails_Panics(t *testing.T) {
	store := newRoomStore(bytes.NewReader(nil), time.Now)
	defer func() {
		if got := recover(); got == nil || !strings.Contains(got.(string), "random source") {
			t.Errorf("recovered %v, want a panic about the random source", got)
		}
	}()

	store.create()
}

func TestRoomStore_Join(t *testing.T) {
	tests := []struct {
		name    string
		code    func(existing string) string
		wantErr error
		wantNum int
	}{
		{"WHEN the code exists THEN the participant gets a token AND the room counts 2 people", func(existing string) string { return existing }, nil, 2},
		{"WHEN no room has the code THEN the join is refused AND the room still counts 1 person", func(string) string { return "ZZZZZZ" }, errRoomNotFound, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestRoomStore()
			code, hostToken := store.create()

			token, err := store.join(tc.code(code))

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if err == nil && (!participantTokenShape.MatchString(token) || token == hostToken) {
				t.Errorf("token %q: want a new 32-digit hex token", token)
			}
			if snapshot, _ := store.room(code, hostToken); snapshot.participants != tc.wantNum {
				t.Errorf("participants = %d, want %d", snapshot.participants, tc.wantNum)
			}
		})
	}
}

func TestRoomStore_Room(t *testing.T) {
	store := newTestRoomStore()
	code, token := store.create()
	otherCode, otherToken := store.create()
	tests := []struct {
		name        string
		code, token string
		wantErr     error
	}{
		{"WHEN a participant reads their room THEN it is returned", code, token, nil},
		{"WHEN the token belongs to another room THEN the reader is not a participant", code, otherToken, errNotAParticipant},
		{"WHEN there is no token THEN the reader is not a participant", otherCode, "", errNotAParticipant},
		{"WHEN no room has the code THEN the room is not found", "ZZZZZZ", token, errRoomNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := store.room(tc.code, tc.token)

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("err = %v, want %v", err, tc.wantErr)
			}
		})
	}
}
