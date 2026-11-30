package main

import (
	"cmp"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

const otherBrowserID = "b7a1c9d2-3e4f-4a5b-8c6d-9e0f1a2b3c4d"

func requestVote(server http.Handler, method, code, questionID, browserID string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "/api/rooms/"+code+"/questions/"+questionID+"/vote", nil)
	if browserID != "" {
		request.Header.Set(browserIDHeader, browserID)
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, request)
	return rec
}

func roomWithQuestions(t *testing.T, server http.Handler, texts ...string) openedRoomResponse {
	t.Helper()
	opened := requestOpenRoom(t, server)
	for _, text := range texts {
		if rec := requestPostQuestion(server, opened.Code, questionBody(text)); rec.Code != http.StatusCreated {
			t.Fatalf("posting %q: status = %d", text, rec.Code)
		}
	}
	return opened
}

func questionsSeenBy(t *testing.T, server http.Handler, code, browserID string) []questionResponse {
	t.Helper()
	var loaded roomResponse
	if err := json.Unmarshal(requestRoom(server, code, browserID).Body.Bytes(), &loaded); err != nil {
		t.Fatalf("loading the room: %v", err)
	}
	return loaded.Questions
}

func TestVote_Changes(t *testing.T) {
	type call struct{ method, browserID string }
	upvote, takeBack := call{http.MethodPut, testBrowserID}, call{http.MethodDelete, testBrowserID}
	tests := []struct {
		name      string
		calls     []call
		wantVotes int
		wantVoted bool
	}{
		{"WHEN a browser upvotes THEN the question has its vote", []call{upvote}, 1, true},
		{"WHEN a browser upvotes twice THEN it counts once", []call{upvote, upvote}, 1, true},
		{"WHEN a browser takes its vote back THEN the vote is gone", []call{upvote, takeBack}, 0, false},
		{"WHEN there is no vote to take back THEN nothing changes", []call{takeBack}, 0, false},
		{"WHEN two browsers upvote THEN both count", []call{upvote, {http.MethodPut, otherBrowserID}}, 2, true},
		{"WHEN another browser takes back THEN this vote stays", []call{upvote, {http.MethodDelete, otherBrowserID}}, 1, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := contractCheckedServer(t)
			opened := roomWithQuestions(t, server, "Why Go?")
			var last *httptest.ResponseRecorder

			for _, each := range tc.calls {
				last = requestVote(server, each.method, strings.ToLower(opened.Code), "1", each.browserID)
			}

			var answered questionResponse
			if err := json.Unmarshal(last.Body.Bytes(), &answered); err != nil || last.Code != http.StatusOK {
				t.Fatalf("last answer = %d %s: %v", last.Code, last.Body, err)
			}
			if answered.Votes != tc.wantVotes || answered.Voted != tc.wantVoted {
				t.Errorf("answered votes = %d voted = %t, want %d %t", answered.Votes, answered.Voted, tc.wantVotes, tc.wantVoted)
			}
		})
	}
}

func TestGetRoom_Voted_IsTheViewersOwn(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithQuestions(t, server, "Why Go?")

	requestVote(server, http.MethodPut, opened.Code, "1", testBrowserID)

	voter := questionsSeenBy(t, server, opened.Code, testBrowserID)[0]
	other := questionsSeenBy(t, server, opened.Code, otherBrowserID)[0]
	if !voter.Voted || other.Voted || voter.Votes != 1 || other.Votes != 1 {
		t.Errorf("voter sees %+v, another browser sees %+v", voter, other)
	}
	if body := requestRoom(server, opened.Code, otherBrowserID).Body.String(); strings.Contains(body, testBrowserID) {
		t.Error("the room gives away the voter's browser id")
	}
}

func TestGetRoom_Order_MostVotesFirstThenOldest(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithQuestions(t, server, "First?", "Second?", "Third?", "Fourth?")
	vote := func(method, questionID, browserID string) {
		requestVote(server, method, opened.Code, questionID, browserID)
	}

	vote(http.MethodPut, "4", testBrowserID)
	vote(http.MethodPut, "2", testBrowserID)
	vote(http.MethodPut, "3", testBrowserID)
	vote(http.MethodPut, "3", otherBrowserID)
	ordered := questionTexts(questionsSeenBy(t, server, opened.Code, testBrowserID))
	vote(http.MethodDelete, "3", testBrowserID)
	vote(http.MethodDelete, "3", otherBrowserID)
	afterTakingBack := questionTexts(questionsSeenBy(t, server, opened.Code, testBrowserID))

	if want := []string{"Third?", "Second?", "Fourth?", "First?"}; !slices.Equal(ordered, want) {
		t.Errorf("order = %q, want %q", ordered, want)
	}
	if want := []string{"Second?", "Fourth?", "First?", "Third?"}; !slices.Equal(afterTakingBack, want) {
		t.Errorf("order after taking back = %q, want %q", afterTakingBack, want)
	}
}

func TestVote_UnknownRoomOrQuestion_IsNotFound(t *testing.T) {
	tests := []struct{ name, code, questionID, message string }{
		{"WHEN no room has the code THEN the room is not found", "NOROOM", "1", roomNotFoundMessage},
		{"WHEN the room has no such question THEN the question is not found", "", "2", questionNotFoundMessage},
		{"WHEN the id is not a number THEN the question is not found", "", "abc", questionNotFoundMessage},
	}
	for _, tc := range tests {
		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			t.Run(tc.name+" AND the method is "+method, func(t *testing.T) {
				server := contractCheckedServer(t)
				opened := roomWithQuestions(t, server, "Why Go?")

				rec := requestVote(server, method, cmp.Or(tc.code, opened.Code), tc.questionID, testBrowserID)

				want := `{"message":"` + tc.message + `"}`
				if rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != want {
					t.Errorf("got %d %s, want 404 %s", rec.Code, rec.Body, want)
				}
			})
		}
	}
}

// A request without a valid browser id breaks the contract on purpose, so it
// goes to the server without the contract check.
func TestVote_BadBrowserID_IsInvalidBeforeAnythingElse(t *testing.T) {
	for _, method := range []string{http.MethodPut, http.MethodDelete} {
		for _, browserID := range []string{"", "short"} {
			t.Run("WHEN "+method+" has the browser id '"+browserID+"' THEN the request is invalid", func(t *testing.T) {
				rec := requestVote(newServer(), method, "NOROOM", "1", browserID)

				want := `{"message":"` + invalidRequestMessage + `"}`
				if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body.String()) != want {
					t.Errorf("got %d %s", rec.Code, rec.Body)
				}
			})
		}
	}
}

func TestVote_Concurrently_EveryBrowserCountsOnceWhileTheRoomIsRead(t *testing.T) {
	const voters = 50
	server := contractCheckedServer(t)
	opened := roomWithQuestions(t, server, "Why Go?")
	var group sync.WaitGroup

	for i := range voters {
		group.Go(func() {
			browserID := "voter-0000000000-" + strconv.Itoa(i)
			requestVote(server, http.MethodPut, opened.Code, "1", browserID)
			requestRoom(server, opened.Code, browserID)
			requestVote(server, http.MethodPut, opened.Code, "1", browserID)
		})
	}
	group.Wait()

	if got := questionsSeenBy(t, server, opened.Code, testBrowserID)[0].Votes; got != voters {
		t.Errorf("votes = %d, want %d", got, voters)
	}
}

func TestVote_ClosedRoom_IsRefusedAndTheVotesStay(t *testing.T) {
	tests := []struct{ name, method, browserID string }{
		{"WHEN a new browser upvotes THEN it is refused", http.MethodPut, otherBrowserID},
		{"WHEN a voter upvotes again THEN it is refused", http.MethodPut, testBrowserID},
		{"WHEN a voter takes the vote back THEN it is refused", http.MethodDelete, testBrowserID},
		{"WHEN a browser without a vote takes back THEN it is refused", http.MethodDelete, otherBrowserID},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := contractCheckedServer(t)
			opened := roomWithQuestions(t, server, "Why Go?")
			requestVote(server, http.MethodPut, opened.Code, "1", testBrowserID)
			requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)

			rec := requestVote(server, tc.method, opened.Code, "1", tc.browserID)

			want := `{"message":"` + roomClosedMessage + `"}`
			if rec.Code != http.StatusConflict || strings.TrimSpace(rec.Body.String()) != want {
				t.Errorf("got %d %s, want 409 %s", rec.Code, rec.Body, want)
			}
			if got := questionsSeenBy(t, server, opened.Code, testBrowserID)[0]; got.Votes != 1 || !got.Voted {
				t.Errorf("question = %+v, want its one vote kept", got)
			}
		})
	}
}

func TestVote_ClosedRoom_UnknownQuestionIsReportedFirst(t *testing.T) {
	server := contractCheckedServer(t)
	opened := roomWithQuestions(t, server, "Why Go?")
	requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)

	rec := requestVote(server, http.MethodPut, opened.Code, "2", testBrowserID)

	want := `{"message":"` + questionNotFoundMessage + `"}`
	if rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("got %d %s, want 404 %s", rec.Code, rec.Body, want)
	}
}

func TestRoomStore_CloseWhileVoting_CountsNothingAfterClosing(t *testing.T) {
	store := newRoomStore()
	opened := store.open()
	_, _ = store.addQuestion(opened.code, "Why Go?")
	var voting sync.WaitGroup
	for i := range 50 {
		voting.Go(func() {
			_, _ = store.changeQuestion(opened.code, "1", "voter-0000000000-"+strconv.Itoa(i), (*question).addVote)
		})
	}

	if err := store.closeRoom(opened.code, opened.presenterKey); err != nil {
		t.Fatal(err)
	}
	atClosing, _ := store.snapshot(opened.code)
	voting.Wait()

	atEnd, _ := store.snapshot(opened.code)
	if atEnd.questions[0].votes != atClosing.questions[0].votes {
		t.Errorf("votes went from %d to %d after closing", atClosing.questions[0].votes, atEnd.questions[0].votes)
	}
}
