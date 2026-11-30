package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func requestCloseRoom(server http.Handler, code, authorization string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPut, "/api/rooms/"+code+"/closed", nil)
	if authorization != "" {
		request.Header.Set("Authorization", authorization)
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, request)
	return rec
}

func isClosed(server http.Handler, code string) bool {
	return strings.Contains(requestRoom(server, code, testBrowserID).Body.String(), `"closed":true`)
}

func TestCloseRoom_PresenterKey_ClosesTheRoomAlsoWhenRepeated(t *testing.T) {
	server := contractCheckedServer(t)
	opened := requestOpenRoom(t, server)

	first := requestCloseRoom(server, strings.ToLower(opened.Code), "Bearer "+opened.PresenterKey)
	second := requestCloseRoom(server, opened.Code, "bearer "+opened.PresenterKey)

	if first.Code != http.StatusNoContent || second.Code != http.StatusNoContent {
		t.Errorf("statuses = %d and %d, want 204 twice", first.Code, second.Code)
	}
	if !isClosed(server, opened.Code) {
		t.Error("the room does not load as closed")
	}
}

func TestCloseRoom_Refusals_LeaveTheRoomOpen(t *testing.T) {
	server := contractCheckedServer(t)
	opened := requestOpenRoom(t, server)
	other := requestOpenRoom(t, server)
	tests := []struct {
		name, code, authorization string
		status                    int
		message                   string
	}{
		{"WHEN no key is sent THEN it answers 401", opened.Code, "", http.StatusUnauthorized, onlyPresenterMessage},
		{"WHEN the scheme is not Bearer THEN it answers 401", opened.Code, "Basic " + opened.PresenterKey, http.StatusUnauthorized, onlyPresenterMessage},
		{"WHEN the key is another room's THEN it answers 403", opened.Code, "Bearer " + other.PresenterKey, http.StatusForbidden, onlyPresenterMessage},
		{"WHEN the room is unknown and no key is sent THEN it answers 404", "NOROOM", "", http.StatusNotFound, roomNotFoundMessage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := requestCloseRoom(server, tc.code, tc.authorization)

			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), strconv.Quote(tc.message)) {
				t.Errorf("got %d %s, want %d %q", rec.Code, rec.Body, tc.status, tc.message)
			}
			if isClosed(server, opened.Code) {
				t.Error("the room was closed")
			}
		})
	}
}

func TestPostQuestion_ClosedRoom_RefusesInTheContractsOrder(t *testing.T) {
	server := contractCheckedServer(t)
	opened := requestOpenRoom(t, server)
	requestPostQuestion(server, opened.Code, questionBody("Why Go?"))
	requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)
	tests := []struct {
		name, text string
		status     int
		message    string
	}{
		{"WHEN the text is acceptable THEN the closed room refuses it", "Too late?", http.StatusConflict, roomClosedMessage},
		{"WHEN the text is empty too THEN the invalid input comes first", " ", http.StatusBadRequest, emptyQuestionMessage},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := requestPostQuestion(server, opened.Code, questionBody(tc.text))

			if rec.Code != tc.status || !strings.Contains(rec.Body.String(), strconv.Quote(tc.message)) {
				t.Errorf("got %d %s, want %d %q", rec.Code, rec.Body, tc.status, tc.message)
			}
			if got := questionTexts(loadedQuestions(t, server, opened.Code)); !slices.Equal(got, []string{"Why Go?"}) {
				t.Errorf("questions = %q", got)
			}
		})
	}
}

func TestRoomStore_CloseWhilePosting_AcceptsNothingAfterClosing(t *testing.T) {
	store := newRoomStore()
	opened := store.open()
	var posting sync.WaitGroup
	for range 50 {
		posting.Go(func() { _, _ = store.addQuestion(opened.code, "Before or after?") })
	}

	if err := store.closeRoom(opened.code, opened.presenterKey); err != nil {
		t.Fatal(err)
	}
	atClosing, _ := store.snapshot(opened.code)
	posting.Wait()

	atEnd, _ := store.snapshot(opened.code)
	if len(atEnd.questions) != len(atClosing.questions) {
		t.Errorf("questions went from %d to %d after closing", len(atClosing.questions), len(atEnd.questions))
	}
}
