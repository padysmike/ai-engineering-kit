package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

func requestOpening(server http.Handler) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/rooms", nil))
	return rec
}

func TestLimits_DefaultServer_Keeps100Rooms(t *testing.T) {
	server := contractCheckedServer(t)
	for range 100 {
		requestOpenRoom(t, server)
	}

	rec := requestOpening(server)

	expectRefusal(t, rec, http.StatusConflict, "No more rooms can be opened right now. Try again later.")
}

func TestLimits_DefaultServer_ARoomTakes500Questions(t *testing.T) {
	server := contractCheckedServer(t)
	opened := requestOpenRoom(t, server)
	for i := range 500 {
		if rec := requestPostQuestion(server, opened.Code, questionBody("Question "+strconv.Itoa(i))); rec.Code != http.StatusCreated {
			t.Fatalf("question %d: %d %s", i+1, rec.Code, rec.Body)
		}
	}

	rec := requestPostQuestion(server, opened.Code, questionBody("One too many?"))

	expectRefusal(t, rec, http.StatusConflict, "This room is full and cannot take more questions")
	if got := len(loadedQuestions(t, server, opened.Code)); got != 500 {
		t.Errorf("the room has %d questions", got)
	}
}

func smallStore(clock *movableClock, limit int) *roomStore {
	rooms := newRoomStoreWithClock(clock.now)
	rooms.maxRooms, rooms.maxQuestions = limit, limit
	return rooms
}

func TestRoomStore_FullServer_CountsClosedRoomsButNotExpiredOnes(t *testing.T) {
	clock := newMovableClock()
	rooms := smallStore(clock, 2)
	first := rooms.open()
	clock.setAge(day)
	second := rooms.open()
	if err := rooms.closeRoom(second.code, second.presenterKey); err != nil {
		t.Fatal(err)
	}

	if _, err := rooms.openWithinCap(); !errors.Is(err, errServerFull) {
		t.Fatalf("with one open and one closed room: %v", err)
	}
	if len(rooms.rooms) != 2 {
		t.Errorf("a refusal left %d rooms", len(rooms.rooms))
	}

	// No cleanup runs: the expired room is still stored.
	clock.setAge(roomLifetime)
	third, err := rooms.openWithinCap()
	if err != nil {
		t.Fatalf("after the first room expired: %v", err)
	}
	if _, found := rooms.find(first.code); found || third.code == first.code {
		t.Error("the expired room is still found")
	}
}

func TestRoomStore_Open_FullServer_Panics(t *testing.T) {
	rooms := smallStore(newMovableClock(), 1)
	rooms.open()
	defer func() {
		if recover() == nil {
			t.Error("open went on without a room")
		}
	}()

	rooms.open()
}

func TestLimits_FullRoom_CountsAnsweredQuestionsAndReportsClosedFirst(t *testing.T) {
	rooms := smallStore(newMovableClock(), 1)
	server := newServerFor(rooms, "")
	opened := requestOpenRoom(t, server)
	requestPostQuestion(server, opened.Code, questionBody("Why Go?"))
	markAnswered(t, server, opened, "1")
	changed, leave, _ := rooms.watch(opened.Code)
	defer leave()

	expectRefusal(t, requestPostQuestion(server, opened.Code, questionBody("One too many?")), http.StatusConflict, roomFullMessage)
	expectRefusal(t, requestPostQuestion(server, opened.Code, questionBody(" ")), http.StatusBadRequest, emptyQuestionMessage)
	select {
	case <-changed:
		t.Error("a refusal sent a signal")
	default:
	}
	if got := questionTexts(loadedQuestions(t, server, opened.Code)); !slices.Equal(got, []string{"Why Go?"}) {
		t.Errorf("questions = %q", got)
	}

	requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)
	expectRefusal(t, requestPostQuestion(server, opened.Code, questionBody("Closed?")), http.StatusConflict, roomClosedMessage)
}

func TestRoomStore_ManyAskForTheLastPlace_OnlyOneGetsIt(t *testing.T) {
	rooms := smallStore(newMovableClock(), 3)
	first := rooms.open()
	rooms.open()
	for range 2 {
		if _, err := rooms.addQuestion(first.code, "Why Go?"); err != nil {
			t.Fatal(err)
		}
	}
	var roomsOpened, questionsAdded atomic.Int32
	var asking sync.WaitGroup

	for range 50 {
		asking.Go(func() {
			if _, err := rooms.openWithinCap(); err == nil {
				roomsOpened.Add(1)
			}
		})
		asking.Go(func() {
			if _, err := rooms.addQuestion(first.code, "Last place?"); err == nil {
				questionsAdded.Add(1)
			}
		})
	}
	asking.Wait()

	view, _ := rooms.snapshot(first.code)
	if roomsOpened.Load() != 1 || len(rooms.rooms) != 3 || questionsAdded.Load() != 1 || len(view.questions) != 3 {
		t.Errorf("opened %d (%d kept), added %d (%d kept)", roomsOpened.Load(), len(rooms.rooms), questionsAdded.Load(), len(view.questions))
	}
}
