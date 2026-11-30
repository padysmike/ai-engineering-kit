package main

import (
	"net/http"
	"slices"
	"strconv"
	"sync"
	"testing"
)

func TestReactions_AnsweredQuestion_FollowsTheContractsOrder(t *testing.T) {
	tests := []struct {
		name, method, emoji, browserID string
		closed                         bool
		status                         int
		message                        string
	}{
		{"WHEN there is no reaction to remove THEN it is refused all the same", http.MethodDelete, "👏", testBrowserID, false, http.StatusConflict, questionAnsweredMessage},
		{"WHEN the room is closed too THEN that is the refusal of an added reaction", http.MethodPut, "👏", testBrowserID, true, http.StatusConflict, roomClosedMessage},
		{"WHEN the room is closed too THEN that is the refusal of a removed reaction", http.MethodDelete, "👍", testBrowserID, true, http.StatusConflict, roomClosedMessage},
		{"WHEN the emoji is not in the set THEN that comes first", http.MethodPut, "🎉", testBrowserID, false, http.StatusBadRequest, emojiNotAvailableMessage},
		{"WHEN the browser id is malformed THEN that comes first", http.MethodPut, "👍", "short", false, http.StatusBadRequest, invalidRequestMessage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := newServer()
			if tc.status == http.StatusConflict {
				server = contractCheckedServer(t)
			}
			opened := roomWithAQuestion(t, server)
			requestReaction(server, http.MethodPut, opened.Code, "1", "👍", testBrowserID)
			markAnswered(t, server, opened, "1")
			if tc.closed {
				requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)
			}

			rec := requestReaction(server, tc.method, opened.Code, "1", tc.emoji, tc.browserID)

			expectRefusal(t, rec, tc.status, tc.message)
			if got, want := reactionsSeenBy(t, server, opened.Code, testBrowserID), reactionsWith(map[string]int{"👍": 1}, "👍"); !slices.Equal(got, want) {
				t.Errorf("reactions = %+v, want %+v", got, want)
			}
		})
	}
}

// answeredStore is a store with one answered question that has a vote and a
// reaction of one browser.
func answeredStore(t *testing.T) (*roomStore, room) {
	t.Helper()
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
	if err := store.markAnswered(opened.code, "1", opened.presenterKey); err != nil {
		t.Fatal(err)
	}
	return store, opened
}

func TestRoomStore_AnsweredQuestion_RefusedChangesSignalNothing(t *testing.T) {
	store, opened := answeredStore(t)
	changed, leave, _ := store.watch(opened.code)
	defer leave()

	for _, change := range []func(*question, string) bool{(*question).addVote, (*question).removeVote, addReaction("👏"), removeReaction("👍")} {
		_, err := store.changeQuestion(opened.code, "1", testBrowserID, change)

		if err != errQuestionAnswered {
			t.Errorf("error = %v, want %v", err, errQuestionAnswered)
		}
	}
	select {
	case <-changed:
		t.Error("a refused change was signalled to the watchers")
	default:
	}
}

func TestRoomStore_MarkWhileReacting_FreezesTheReactions(t *testing.T) {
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

	if err := store.markAnswered(opened.code, "1", opened.presenterKey); err != nil {
		t.Fatal(err)
	}
	marked, _ := store.snapshot(opened.code)
	reacting.Wait()

	later, _ := store.snapshot(opened.code)
	if got, want := later.questions[0].reactions, marked.questions[0].reactions; !slices.Equal(got, want) {
		t.Errorf("reactions went from %+v to %+v after marking", want, got)
	}
}
