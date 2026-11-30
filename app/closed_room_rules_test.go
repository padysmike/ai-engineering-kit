package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"sync"
	"testing"
)

func TestClosedRoom_AnsweredQuestion_EveryChangeSaysTheRoomIsClosed(t *testing.T) {
	vote := func(method string) func(http.Handler, string) *httptest.ResponseRecorder {
		return func(server http.Handler, code string) *httptest.ResponseRecorder {
			return requestVote(server, method, code, "1", testBrowserID)
		}
	}
	reaction := func(method, emoji string) func(http.Handler, string) *httptest.ResponseRecorder {
		return func(server http.Handler, code string) *httptest.ResponseRecorder {
			return requestReaction(server, method, code, "1", emoji, testBrowserID)
		}
	}
	// The browser has voted and reacted with 👍, so some of these would change
	// nothing in an open question.
	tests := []struct {
		name    string
		request func(http.Handler, string) *httptest.ResponseRecorder
	}{
		{"WHEN a vote is repeated THEN it is refused", vote(http.MethodPut)},
		{"WHEN a vote is taken back THEN it is refused", vote(http.MethodDelete)},
		{"WHEN a reaction is repeated THEN it is refused", reaction(http.MethodPut, "👍")},
		{"WHEN a missing reaction is removed THEN it is refused", reaction(http.MethodDelete, "👏")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := contractCheckedServer(t)
			opened := roomWithAQuestion(t, server)
			requestVote(server, http.MethodPut, opened.Code, "1", testBrowserID)
			requestReaction(server, http.MethodPut, opened.Code, "1", "👍", testBrowserID)
			markAnswered(t, server, opened, "1")
			requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)

			expectRefusal(t, tc.request(server, opened.Code), http.StatusConflict, roomClosedMessage)
		})
	}
}

func TestRoomStore_ClosedRoom_RefusesWithoutSignalAndStillMarks(t *testing.T) {
	store := newRoomStore()
	opened := store.open()
	if _, err := store.addQuestion(opened.code, "Why Go?"); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*question, string) bool{(*question).addVote, addReaction("👍")} {
		if _, err := store.changeQuestion(opened.code, "1", testBrowserID, change); err != nil {
			t.Fatal(err)
		}
	}
	if err := store.closeRoom(opened.code, opened.presenterKey); err != nil {
		t.Fatal(err)
	}
	changed, leave, _ := store.watch(opened.code)
	defer leave()
	signalled := func() bool {
		select {
		case <-changed:
			return true
		default:
			return false
		}
	}
	before, _ := store.snapshotFor(opened.code, testBrowserID)

	for _, change := range []func(*question, string) bool{(*question).addVote, (*question).removeVote, addReaction("👏"), removeReaction("👍")} {
		if _, err := store.changeQuestion(opened.code, "1", testBrowserID, change); !errors.Is(err, errRoomClosed) {
			t.Errorf("error = %v, want %v", err, errRoomClosed)
		}
	}
	if signalled() {
		t.Error("a refused change was signalled to the watchers")
	}

	if err := store.markAnswered(opened.code, "1", opened.presenterKey); err != nil {
		t.Fatal(err)
	}

	if !signalled() {
		t.Error("the mark was not signalled to the watchers")
	}
	after, _ := store.snapshotFor(opened.code, testBrowserID)
	was, is := before.questions[0], after.questions[0]
	if !is.answered || is.votes != was.votes || is.voted != was.voted || !slices.Equal(is.reactions, was.reactions) {
		t.Errorf("marking turned %+v into %+v", was, is)
	}
}

func TestRoomStore_CloseWhileReacting_ChangesNothingAfterClosing(t *testing.T) {
	store := newRoomStore()
	opened := store.open()
	if _, err := store.addQuestion(opened.code, "Why Go?"); err != nil {
		t.Fatal(err)
	}
	var reacting sync.WaitGroup
	for i := range 50 {
		reacting.Go(func() {
			browserID := "reactor-000000000-" + strconv.Itoa(i)
			_, _ = store.changeQuestion(opened.code, "1", browserID, addReaction("👍"))
			_, _ = store.changeQuestion(opened.code, "1", browserID, removeReaction("👍"))
		})
	}

	if err := store.closeRoom(opened.code, opened.presenterKey); err != nil {
		t.Fatal(err)
	}
	atClosing, _ := store.snapshot(opened.code)
	reacting.Wait()

	atEnd, _ := store.snapshot(opened.code)
	if got, want := atEnd.questions[0].reactions, atClosing.questions[0].reactions; !slices.Equal(got, want) {
		t.Errorf("reactions went from %+v to %+v after closing", want, got)
	}
}
