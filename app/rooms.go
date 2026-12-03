package main

import (
	"cmp"
	"encoding/hex"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	roomCodeLength      = 6
	roomCodeAlphabet    = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	participantTokenLen = 16
	maxQuestionRunes    = 280
	maxPeopleInRoom     = 67
	tiltAtQuestions     = 67
)

var (
	errRoomNotFound    = errors.New("room not found")
	errNotAParticipant = errors.New("not a participant of this room")
	errQuestionEmpty   = errors.New("question is empty")
	errQuestionTooLong = errors.New("question is too long")
	errQuestionMissing = errors.New("question not found")
	errAlreadyUpvoted  = errors.New("question already upvoted by this participant")
	errRoomFull        = errors.New("room is full")
)

type room struct {
	code         string
	createdAt    time.Time
	participants map[string]bool
	questions    []*question
}

// question keeps the tokens that upvoted it, so each participant counts once.
type question struct {
	id        string
	text      string
	upvotedBy map[string]bool
}

// roomSnapshot is what one participant may read about a room besides its
// questions.
type roomSnapshot struct {
	code         string
	participants int
	tilting      bool
}

type questionSnapshot struct {
	id      string
	text    string
	upvotes int
}

func (q *question) snapshot() questionSnapshot {
	return questionSnapshot{id: q.id, text: q.text, upvotes: len(q.upvotedBy)}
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
	if len(r.participants) >= maxPeopleInRoom {
		return "", errRoomFull
	}
	token := s.newToken()
	r.participants[token] = true
	return token, nil
}

func (s *roomStore) room(code, token string) (roomSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.memberRoom(code, token)
	if err != nil {
		return roomSnapshot{}, err
	}
	return roomSnapshot{code: r.code, participants: len(r.participants), tilting: r.tilting()}, nil
}

// tilting tells whether the room holds enough questions for its list to tilt.
// getRoom reads it in a lock apart from the questions; questions are never
// removed, so the flag can only lag one poll behind the list.
func (r *room) tilting() bool {
	return len(r.questions) >= tiltAtQuestions
}

// questions lists the room's questions with the most upvoted first; questions
// with as many upvotes keep the order they were asked in.
func (s *roomStore) questions(code, token string) ([]questionSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.memberRoom(code, token)
	if err != nil {
		return nil, err
	}
	questions := make([]questionSnapshot, len(r.questions))
	for i, q := range r.questions {
		questions[i] = q.snapshot()
	}
	slices.SortStableFunc(questions, func(a, b questionSnapshot) int { return cmp.Compare(b.upvotes, a.upvotes) })
	return questions, nil
}

// ask adds a question with the text trimmed of spaces. The text must have 1 to
// maxQuestionRunes characters, counted as runes.
func (s *roomStore) ask(code, token, text string) (questionSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.memberRoom(code, token)
	if err != nil {
		return questionSnapshot{}, err
	}
	text = strings.TrimSpace(text)
	switch {
	case text == "":
		return questionSnapshot{}, errQuestionEmpty
	case utf8.RuneCountInString(text) > maxQuestionRunes:
		return questionSnapshot{}, errQuestionTooLong
	}
	q := &question{id: "q" + strconv.Itoa(len(r.questions)+1), text: text, upvotedBy: map[string]bool{}}
	r.questions = append(r.questions, q)
	return q.snapshot(), nil
}

// upvote counts the participant's upvote on the question, once per participant.
func (s *roomStore) upvote(code, token, questionID string) (questionSnapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, err := s.memberRoom(code, token)
	if err != nil {
		return questionSnapshot{}, err
	}
	i := slices.IndexFunc(r.questions, func(q *question) bool { return q.id == questionID })
	if i < 0 {
		return questionSnapshot{}, errQuestionMissing
	}
	q := r.questions[i]
	if q.upvotedBy[token] {
		return questionSnapshot{}, errAlreadyUpvoted
	}
	q.upvotedBy[token] = true
	return q.snapshot(), nil
}

// memberRoom returns the room if token belongs to one of its participants.
// The caller holds s.mu.
func (s *roomStore) memberRoom(code, token string) (*room, error) {
	r, ok := s.rooms[code]
	if !ok {
		return nil, errRoomNotFound
	}
	if !r.participants[token] {
		return nil, errNotAParticipant
	}
	return r, nil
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
