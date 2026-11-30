package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

func requestMarkAnswered(server http.Handler, code, questionID, key string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPut, "/api/rooms/"+code+"/questions/"+questionID+"/answered", nil)
	if key != "" {
		request.Header.Set("Authorization", "Bearer "+key)
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, request)
	return rec
}

func markAnswered(t *testing.T, server http.Handler, opened openedRoomResponse, questionID string) {
	t.Helper()
	if rec := requestMarkAnswered(server, opened.Code, questionID, opened.PresenterKey); rec.Code != http.StatusNoContent {
		t.Fatalf("marking question %s: %d %s", questionID, rec.Code, rec.Body)
	}
}

// expectRefusal checks the status and the message of a refusal.
func expectRefusal(t *testing.T, rec *httptest.ResponseRecorder, status int, message string) {
	t.Helper()
	want := `{"message":"` + message + `"}`
	if got := strings.TrimSpace(rec.Body.String()); rec.Code != status || got != want {
		t.Errorf("got %d %s, want %d %s", rec.Code, got, status, want)
	}
}

func TestMarkQuestionAnswered_PresenterKey_MarksAlsoWhenRepeated(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithQuestions(t, server, "Why Go?", "Why not?")

	markAnswered(t, server, opened, "1")
	markAnswered(t, server, opened, "1")

	seen := questionsSeenBy(t, server, opened.Code, testBrowserID)
	if seen[0].ID != "2" || seen[0].Answered || !seen[1].Answered {
		t.Errorf("questions = %+v", seen)
	}
}

func TestMarkQuestionAnswered_ClosedRoom_StillMarks(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithQuestions(t, server, "Why Go?")
	requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)

	markAnswered(t, server, opened, "1")

	if !questionsSeenBy(t, server, opened.Code, testBrowserID)[0].Answered {
		t.Error("the question is not answered")
	}
}

func TestMarkQuestionAnswered_Refusals_FollowTheContractsOrder(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithQuestions(t, server, "Why Go?")
	other := requestOpenRoom(t, server)
	tests := []struct {
		name, code, question, key string
		status                    int
		message                   string
	}{
		{"WHEN no room has the code THEN that comes before the key", "NOROOM", "1", "", http.StatusNotFound, roomNotFoundMessage},
		{"WHEN no key is sent THEN that comes before the question", opened.Code, "9", "", http.StatusUnauthorized, onlyPresenterMessage},
		{"WHEN the key is another room's THEN that comes before the question", opened.Code, "9", other.PresenterKey, http.StatusForbidden, onlyPresenterMessage},
		{"WHEN the key is another room's THEN the question is not marked", opened.Code, "1", other.PresenterKey, http.StatusForbidden, onlyPresenterMessage},
		{"WHEN the room has no such question THEN it is not found", opened.Code, "9", opened.PresenterKey, http.StatusNotFound, questionNotFoundMessage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := requestMarkAnswered(server, tc.code, tc.question, tc.key)

			expectRefusal(t, rec, tc.status, tc.message)
			if questionsSeenBy(t, server, opened.Code, testBrowserID)[0].Answered {
				t.Error("the question was marked")
			}
		})
	}
}

func TestVote_AnsweredQuestion_IsFrozen(t *testing.T) {
	tests := []struct {
		name, method string
		closed       bool
		message      string
	}{
		{"WHEN an answered question is upvoted THEN it is refused", http.MethodPut, false, questionAnsweredMessage},
		{"WHEN a vote on an answered question is taken back THEN it is refused", http.MethodDelete, false, questionAnsweredMessage},
		{"WHEN the room is closed too THEN that is the refusal", http.MethodPut, true, roomClosedMessage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := contractCheckedServer(t)
			opened := roomWithQuestions(t, server, "Why Go?")
			requestVote(server, http.MethodPut, opened.Code, "1", testBrowserID)
			markAnswered(t, server, opened, "1")
			if tc.closed {
				requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)
			}
			browser := testBrowserID
			if tc.method == http.MethodPut {
				browser = otherBrowserID
			}

			rec := requestVote(server, tc.method, opened.Code, "1", browser)

			expectRefusal(t, rec, http.StatusConflict, tc.message)
			if got := questionsSeenBy(t, server, opened.Code, testBrowserID)[0]; got.Votes != 1 || !got.Voted {
				t.Errorf("question = %+v, want its one vote", got)
			}
		})
	}
}

func TestRoom_AnsweredQuestions_ComeLastByVotesThenAge(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithQuestions(t, server, "1", "2", "3", "4", "5")
	for _, vote := range [][2]string{{"2", testBrowserID}, {"2", otherBrowserID}, {"4", testBrowserID}, {"5", testBrowserID}} {
		requestVote(server, http.MethodPut, opened.Code, vote[0], vote[1])
	}

	for _, id := range []string{"1", "2", "3"} {
		markAnswered(t, server, opened, id)
	}

	var order []string
	for _, each := range questionsSeenBy(t, server, opened.Code, testBrowserID) {
		order = append(order, each.ID)
	}
	if want := []string{"4", "5", "2", "1", "3"}; !slices.Equal(order, want) {
		t.Errorf("order = %v, want %v", order, want)
	}
}

func TestRoomStore_MarkWhileVoting_FreezesTheVotes(t *testing.T) {
	store := newRoomStore()
	opened := store.open()
	if _, err := store.addQuestion(opened.code, "Why Go?"); err != nil {
		t.Fatal(err)
	}
	var voters sync.WaitGroup
	for range 50 {
		voters.Go(func() {
			_, _ = store.changeQuestion(opened.code, "1", testBrowserID, (*question).addVote)
			_, _ = store.changeQuestion(opened.code, "1", testBrowserID, (*question).removeVote)
		})
	}

	if err := store.markAnswered(opened.code, "1", opened.presenterKey); err != nil {
		t.Fatal(err)
	}
	marked, _ := store.snapshot(opened.code)
	voters.Wait()

	if later, _ := store.snapshot(opened.code); later.questions[0].votes != marked.questions[0].votes {
		t.Errorf("votes went from %d to %d after marking", marked.questions[0].votes, later.questions[0].votes)
	}
}

func TestRoomStore_MarkAnswered_SignalsWatchersOnlyTheFirstTime(t *testing.T) {
	store := newRoomStore()
	opened := store.open()
	if _, err := store.addQuestion(opened.code, "Why Go?"); err != nil {
		t.Fatal(err)
	}
	changed, unsubscribe, _ := store.watch(opened.code)
	defer unsubscribe()
	signalled := func() bool {
		select {
		case <-changed:
			return true
		default:
			return false
		}
	}
	for _, tc := range []struct {
		name string
		want bool
	}{{"WHEN a question is marked THEN the watchers hear of it", true}, {"WHEN it is marked again THEN they hear nothing", false}} {
		if err := store.markAnswered(opened.code, "1", opened.presenterKey); err != nil {
			t.Fatal(err)
		}

		if got := signalled(); got != tc.want {
			t.Errorf("%s: signalled = %t", tc.name, got)
		}
	}
}
