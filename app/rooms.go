package main

import (
	"cmp"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const roomCodeLength = 6

var (
	errRoomNotFound      = errors.New("no room has this code")
	errQuestionNotFound  = errors.New("the room has no question with this id")
	errRoomClosed        = errors.New("the room is closed")
	errQuestionAnswered  = errors.New("the question is answered")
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
	openedAt  time.Time
	questions []*question
	watchers  map[chan struct{}]bool
}

// roomView is a copy of a room as one browser sees it.
type roomView struct {
	room
	questions []questionView
}

// roomStore owns every room of one server instance and is safe for concurrent
// requests.
type roomStore struct {
	mu      sync.Mutex
	rooms   map[string]*storedRoom
	newCode func() string
	now     func() time.Time
	// The caps. Tests lower them before they fill the store.
	maxRooms     int
	maxQuestions int
}

func newRoomStore() *roomStore {
	return newRoomStoreWithClock(time.Now)
}

func newRoomStoreWithClock(now func() time.Time) *roomStore {
	return &roomStore{
		rooms: map[string]*storedRoom{}, newCode: randomRoomCode, now: now,
		maxRooms: defaultMaxRooms, maxQuestions: defaultMaxQuestions,
	}
}

func randomRoomCode() string {
	return rand.Text()[:roomCodeLength]
}

// openWithinCap opens a room, unless the server keeps as many as it may.
func (s *roomStore) openWithinCap() (room, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.keptRooms() >= s.maxRooms {
		return room{}, errServerFull
	}
	return s.add(), nil
}

// open is openWithinCap for a caller that knows there is space, such as a test.
// The API uses openWithinCap. A full server makes open panic, so that such a
// caller does not go on with a room that does not exist.
func (s *roomStore) open() room {
	opened, err := s.openWithinCap()
	if err != nil {
		panic("open: the server is full; use openWithinCap")
	}
	return opened
}

// add stores a new room. The caller holds mu.
func (s *roomStore) add() room {
	code := s.newCode()
	for s.isTaken(code) {
		code = s.newCode()
	}
	// The code may be that of an expired room that has not been removed yet.
	s.remove(code)
	opened := room{code: code, presenterKey: rand.Text()}
	s.rooms[code] = &storedRoom{room: opened, openedAt: s.now(), watchers: map[chan struct{}]bool{}}
	return opened
}

func (s *roomStore) isTaken(code string) bool {
	_, taken := s.lookUp(code)
	return taken
}

// lookUp finds a room that has not expired by its code, written in either
// case. The caller holds mu.
func (s *roomStore) lookUp(code string) (*storedRoom, bool) {
	found, ok := s.rooms[strings.ToUpper(code)]
	if !ok || s.expired(found) {
		return nil, false
	}
	return found, true
}

func (s *roomStore) find(code string) (room, bool) {
	found, ok := s.snapshot(code)
	return found.room, ok
}

// snapshot is the room as a browser that has not voted sees it.
func (s *roomStore) snapshot(code string) (roomView, bool) {
	return s.snapshotFor(code, "")
}

// snapshotFor copies a room with its questions in the order to show them, as
// one browser sees them, so the caller can read them while the room changes.
func (s *roomStore) snapshotFor(code, browserID string) (roomView, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.lookUp(code)
	if !ok {
		return roomView{}, false
	}
	questions := make([]questionView, len(found.questions))
	for i, each := range found.questions {
		questions[i] = each.viewFor(browserID)
	}
	// Stable: of two questions that rank the same, the older one stays first.
	slices.SortStableFunc(questions, showOrder)
	return roomView{room: found.room, questions: questions}, true
}

// showOrder puts open questions before answered ones, and then those with more
// votes first.
func showOrder(a, b questionView) int {
	return cmp.Or(cmp.Compare(answeredRank(a), answeredRank(b)), cmp.Compare(b.votes, a.votes))
}

func answeredRank(q questionView) int {
	if q.answered {
		return 1
	}
	return 0
}

func (r *storedRoom) question(id string) (*question, bool) {
	i := slices.IndexFunc(r.questions, func(q *question) bool { return q.id == id })
	if i < 0 {
		return nil, false
	}
	return r.questions[i], true
}

func (s *roomStore) addQuestion(code, text string) (questionView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.lookUp(code)
	if !ok {
		return questionView{}, errRoomNotFound
	}
	switch {
	case found.closed:
		return questionView{}, errRoomClosed
	case len(found.questions) >= s.maxQuestions:
		return questionView{}, errRoomFull
	}
	added := &question{id: strconv.Itoa(len(found.questions) + 1), text: text, voters: map[string]bool{}}
	found.questions = append(found.questions, added)
	found.signalChange()
	return added.viewFor(""), nil
}

// changeQuestion applies what one browser does to a question and returns the
// question as that browser then sees it.
func (s *roomStore) changeQuestion(code, questionID, browserID string, change func(*question, string) bool) (questionView, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, ok := s.lookUp(code)
	if !ok {
		return questionView{}, errRoomNotFound
	}
	asked, ok := found.question(questionID)
	switch {
	case !ok:
		return questionView{}, errQuestionNotFound
	case found.closed:
		return questionView{}, errRoomClosed
	case asked.answered:
		return questionView{}, errQuestionAnswered
	}
	if change(asked, browserID) {
		found.signalChange()
	}
	return asked.viewFor(browserID), nil
}

// markAnswered marks a question for good, also in a closed room. Marking it
// again changes nothing.
func (s *roomStore) markAnswered(code, questionID, presenterKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, err := s.presented(code, presenterKey)
	if err != nil {
		return err
	}
	asked, ok := found.question(questionID)
	if !ok {
		return errQuestionNotFound
	}
	if !asked.answered {
		asked.answered = true
		found.signalChange()
	}
	return nil
}

// closeRoom closes a room for good. Closing a closed room changes nothing.
func (s *roomStore) closeRoom(code, presenterKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	found, err := s.presented(code, presenterKey)
	if err != nil {
		return err
	}
	if !found.closed {
		found.closed = true
		found.signalChange()
	}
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
