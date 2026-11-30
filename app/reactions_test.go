package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func requestReaction(server http.Handler, method, code, questionID, emoji, browserID string) *httptest.ResponseRecorder {
	path := "/api/rooms/" + code + "/questions/" + questionID + "/reactions/" + url.PathEscape(emoji)
	request := httptest.NewRequest(method, path, nil)
	request.Header.Set(browserIDHeader, browserID)
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, request)
	return rec
}

// roomWithAQuestion opens a room and posts one question, whose id is "1".
func roomWithAQuestion(t *testing.T, server http.Handler) openedRoomResponse {
	t.Helper()
	opened := requestOpenRoom(t, server)
	requestPostQuestion(server, opened.Code, questionBody("Why Go?"))
	return opened
}

func reactionsSeenBy(t *testing.T, server http.Handler, code, browserID string) []reactionResponse {
	t.Helper()
	return questionsSeenBy(t, server, code, browserID)[0].Reactions
}

func reactionsWith(counts map[string]int, reacted ...string) []reactionResponse {
	want := make([]reactionResponse, len(reactionEmojis))
	for i, emoji := range reactionEmojis {
		want[i] = reactionResponse{Emoji: emoji, Count: counts[emoji], Reacted: slices.Contains(reacted, emoji)}
	}
	return want
}

func TestReactions_EveryEmojiOfTheSet_IsAddedOnceAndRemoved(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithAQuestion(t, server)
	for _, emoji := range []string{"👍", "❤️", "😂", "🤔", "👏"} {
		for _, call := range []struct {
			method string
			count  int
		}{{http.MethodPut, 1}, {http.MethodPut, 1}, {http.MethodDelete, 0}, {http.MethodDelete, 0}} {
			rec := requestReaction(server, call.method, strings.ToLower(opened.Code), "1", emoji, testBrowserID)

			var answered questionResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &answered); err != nil || rec.Code != http.StatusOK {
				t.Fatalf("%s %s: %d %s", call.method, emoji, rec.Code, rec.Body)
			}
			want := reactionsWith(map[string]int{emoji: call.count})
			want[slices.Index(reactionEmojis, emoji)].Reacted = call.count == 1
			if !slices.Equal(answered.Reactions, want) {
				t.Errorf("%s %s: reactions = %+v, want %+v", call.method, emoji, answered.Reactions, want)
			}
		}
	}
}

func TestReactions_SeveralBrowsers_CountEachAndSeeOnlyTheirOwn(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithAQuestion(t, server)

	requestReaction(server, http.MethodPut, opened.Code, "1", "👍", testBrowserID)
	requestReaction(server, http.MethodPut, opened.Code, "1", "👏", testBrowserID)
	requestReaction(server, http.MethodPut, opened.Code, "1", "👍", otherBrowserID)

	counts := map[string]int{"👍": 2, "👏": 1}
	if got, want := reactionsSeenBy(t, server, opened.Code, testBrowserID), reactionsWith(counts, "👍", "👏"); !slices.Equal(got, want) {
		t.Errorf("the first browser sees %+v, want %+v", got, want)
	}
	if got, want := reactionsSeenBy(t, server, opened.Code, otherBrowserID), reactionsWith(counts, "👍"); !slices.Equal(got, want) {
		t.Errorf("the second browser sees %+v, want %+v", got, want)
	}
}

func TestReactions_DoNotChangeVotesOrOrder(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithAQuestion(t, server)
	requestPostQuestion(server, opened.Code, questionBody("Newer?"))

	requestReaction(server, http.MethodPut, opened.Code, "2", "👍", testBrowserID)

	questions := questionsSeenBy(t, server, opened.Code, testBrowserID)
	if got := questionTexts(questions); !slices.Equal(got, []string{"Why Go?", "Newer?"}) || questions[1].Votes != 0 || questions[1].Voted {
		t.Errorf("questions = %+v", questions)
	}
}

func TestReactions_Refusals_ComeInTheContractsOrderAndChangeNothing(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithAQuestion(t, server)
	tests := []struct {
		name, code, questionID, emoji, browserID string
		status                                   int
		message                                  string
	}{
		{"WHEN the emoji is outside the set THEN it answers 400", opened.Code, "1", "💩", testBrowserID, 400, emojiNotAvailableMessage},
		{"WHEN the heart lacks its variation selector THEN it answers 400", opened.Code, "1", "❤", testBrowserID, 400, emojiNotAvailableMessage},
		{"WHEN the emoji and the room are both wrong THEN the emoji comes first", "NOROOM", "1", "💩", testBrowserID, 400, emojiNotAvailableMessage},
		{"WHEN no room has the code THEN it answers 404", "NOROOM", "1", "👍", testBrowserID, 404, roomNotFoundMessage},
		{"WHEN the question is unknown THEN it answers 404", opened.Code, "9", "👍", testBrowserID, 404, questionNotFoundMessage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			for _, method := range []string{http.MethodPut, http.MethodDelete} {
				rec := requestReaction(server, method, tc.code, tc.questionID, tc.emoji, tc.browserID)

				if rec.Code != tc.status || !strings.Contains(rec.Body.String(), strconv.Quote(tc.message)) {
					t.Errorf("%s: got %d %s, want %d %q", method, rec.Code, rec.Body, tc.status, tc.message)
				}
			}
			if got := reactionsSeenBy(t, server, opened.Code, testBrowserID); !slices.Equal(got, reactionsWith(nil)) {
				t.Errorf("reactions = %+v", got)
			}
		})
	}
}

func TestReactions_MalformedBrowserID_IsRefused(t *testing.T) {
	// Not through the contract check, which also refuses the request.
	server := newServer()

	rec := requestReaction(server, http.MethodPut, "NOROOM", "1", "👍", "short")

	if rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), invalidRequestMessage) {
		t.Errorf("got %d %s", rec.Code, rec.Body)
	}
}

func TestReactions_ClosedRoom_RefusesAddingAndRemoving(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithAQuestion(t, server)
	requestReaction(server, http.MethodPut, opened.Code, "1", "👍", testBrowserID)
	requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)

	for _, call := range []struct{ method, emoji string }{{http.MethodPut, "👏"}, {http.MethodDelete, "👍"}, {http.MethodPut, "👍"}} {
		rec := requestReaction(server, call.method, opened.Code, "1", call.emoji, testBrowserID)

		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), strconv.Quote(roomClosedMessage)) {
			t.Errorf("%s %s: got %d %s, want 409", call.method, call.emoji, rec.Code, rec.Body)
		}
	}
	if got, want := reactionsSeenBy(t, server, opened.Code, testBrowserID), reactionsWith(map[string]int{"👍": 1}, "👍"); !slices.Equal(got, want) {
		t.Errorf("reactions = %+v, want %+v", got, want)
	}
}

func TestRoomStore_Reactions_SignalOnlyChangesAndStandConcurrency(t *testing.T) {
	store := newRoomStore()
	opened := store.open()
	_, _ = store.addQuestion(opened.code, "Why Go?")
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
	steps := []struct {
		change func(string) func(*question, string) bool
		want   bool
	}{{removeReaction, false}, {addReaction, true}, {addReaction, false}, {removeReaction, true}, {removeReaction, false}}
	for i, step := range steps {
		if _, err := store.changeQuestion(opened.code, "1", testBrowserID, step.change("👍")); err != nil {
			t.Fatal(err)
		}
		if got := signalled(); got != step.want {
			t.Errorf("step %d: signalled = %t, want %t", i, got, step.want)
		}
	}

	var reacting sync.WaitGroup
	for i := range 50 {
		reacting.Go(func() {
			_, _ = store.changeQuestion(opened.code, "1", "reactor-000000000-"+strconv.Itoa(i), addReaction("👍"))
		})
		reacting.Go(func() { store.snapshotFor(opened.code, testBrowserID) })
	}
	reacting.Wait()

	view, _ := store.snapshot(opened.code)
	if got := view.questions[0].reactions[0].Count; got != 50 {
		t.Errorf("count = %d, want 50", got)
	}
}

func TestReactions_AnsweredQuestion_RefusesAddingAndRemoving(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithAQuestion(t, server)
	requestReaction(server, http.MethodPut, opened.Code, "1", "👍", testBrowserID)
	markAnswered(t, server, opened, "1")

	for _, call := range []struct{ method, emoji string }{{http.MethodPut, "👏"}, {http.MethodDelete, "👍"}, {http.MethodPut, "👍"}} {
		rec := requestReaction(server, call.method, opened.Code, "1", call.emoji, testBrowserID)

		if rec.Code != http.StatusConflict || !strings.Contains(rec.Body.String(), strconv.Quote(questionAnsweredMessage)) {
			t.Errorf("%s %s: got %d %s, want 409", call.method, call.emoji, rec.Code, rec.Body)
		}
	}
	if got, want := reactionsSeenBy(t, server, opened.Code, testBrowserID), reactionsWith(map[string]int{"👍": 1}, "👍"); !slices.Equal(got, want) {
		t.Errorf("reactions = %+v, want %+v", got, want)
	}
}
