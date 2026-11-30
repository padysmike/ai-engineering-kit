package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

func requestPostQuestion(server http.Handler, code, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/api/rooms/"+code+"/questions", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, request)
	return rec
}

func questionBody(text string) string {
	body, _ := json.Marshal(map[string]string{"text": text})
	return string(body)
}

func loadedQuestions(t *testing.T, server http.Handler, code string) []questionResponse {
	t.Helper()
	var loaded roomResponse
	if err := json.Unmarshal(requestRoom(server, code, testBrowserID).Body.Bytes(), &loaded); err != nil {
		t.Fatalf("loading the room: %v", err)
	}
	return loaded.Questions
}

func questionTexts(questions []questionResponse) []string {
	texts := make([]string, len(questions))
	for i, each := range questions {
		texts[i] = each.Text
	}
	return texts
}

func TestPostQuestion_NewQuestion_AnswersEveryFieldAtItsStart(t *testing.T) {
	server := contractCheckedServer(t)
	opened := requestOpenRoom(t, server)

	rec := requestPostQuestion(server, strings.ToLower(opened.Code), questionBody("Why Go?"))

	want := `{"id":"1","text":"Why Go?","votes":0,"voted":false,"answered":false,"reactions":[` +
		`{"emoji":"👍","count":0,"reacted":false},{"emoji":"` + "❤️" + `","count":0,"reacted":false},` +
		`{"emoji":"😂","count":0,"reacted":false},{"emoji":"🤔","count":0,"reacted":false},` +
		`{"emoji":"👏","count":0,"reacted":false}]}`
	if rec.Code != http.StatusCreated || strings.TrimSpace(rec.Body.String()) != want {
		t.Errorf("got %d %s, want 201 %s", rec.Code, rec.Body, want)
	}
}

func TestPostQuestion_SeveralQuestions_AreLoadedOldestFirstWithOwnIDs(t *testing.T) {
	server := contractCheckedServer(t)
	opened := requestOpenRoom(t, server)

	for _, text := range []string{"First?", "Second?", "Third?"} {
		requestPostQuestion(server, opened.Code, questionBody(text))
	}

	loaded := loadedQuestions(t, server, opened.Code)
	if got, want := questionTexts(loaded), []string{"First?", "Second?", "Third?"}; !slices.Equal(got, want) {
		t.Fatalf("texts = %q, want %q", got, want)
	}
	if loaded[0].ID == loaded[1].ID || loaded[1].ID == loaded[2].ID || loaded[0].ID == loaded[2].ID {
		t.Errorf("ids are not unique: %q %q %q", loaded[0].ID, loaded[1].ID, loaded[2].ID)
	}
}

// Every body here follows the contract's request schema, so the refusals can go
// through the contract check.
func TestPostQuestion_TextLimits(t *testing.T) {
	tests := []struct {
		name, text, stored, message string
		status                      int
	}{
		{"WHEN the text has 280 characters THEN it is accepted", strings.Repeat("a", 280), strings.Repeat("a", 280), "", http.StatusCreated},
		{"WHEN the text has 281 characters THEN it is refused", strings.Repeat("a", 281), "", tooLongQuestionMessage, http.StatusBadRequest},
		{"WHEN the text has 280 four byte characters THEN it is accepted", strings.Repeat("😀", 280), strings.Repeat("😀", 280), "", http.StatusCreated},
		{"WHEN the text has 281 four byte characters THEN it is refused", strings.Repeat("😀", 281), "", tooLongQuestionMessage, http.StatusBadRequest},
		{"WHEN code points make 281 of fewer visible characters THEN it is refused", strings.Repeat("é", 140) + "e", "", tooLongQuestionMessage, http.StatusBadRequest},
		{"WHEN space surrounds 280 characters THEN it is trimmed AND accepted", " \n " + strings.Repeat("a", 280) + "\t ", strings.Repeat("a", 280), "", http.StatusCreated},
		{"WHEN the text has a line break inside THEN it is kept", " one\ntwo ", "one\ntwo", "", http.StatusCreated},
		{"WHEN the text is empty THEN it is refused", "", "", emptyQuestionMessage, http.StatusBadRequest},
		{"WHEN the text is only space THEN it is refused", " \n\t ", "", emptyQuestionMessage, http.StatusBadRequest},
		{"WHEN a long text makes the body larger than 16 KiB THEN the request is invalid", strings.Repeat("a", 17000), "", invalidRequestMessage, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := contractCheckedServer(t)
			opened := requestOpenRoom(t, server)

			rec := requestPostQuestion(server, opened.Code, questionBody(tc.text))

			stored := strings.Join(questionTexts(loadedQuestions(t, server, opened.Code)), "|")
			if rec.Code != tc.status || stored != tc.stored {
				t.Errorf("status = %d, stored %q", rec.Code, stored)
			}
			if tc.message != "" && strings.TrimSpace(rec.Body.String()) != `{"message":"`+tc.message+`"}` {
				t.Errorf("answer = %s, want %q", rec.Body, tc.message)
			}
		})
	}
}

// These bodies break the request schema, which the contract check would report
// as a failure of the test itself, so they go to the server without it.
func TestPostQuestion_BodyOutsideTheSchema_IsInvalidAndStoresNothing(t *testing.T) {
	bodies := []struct{ name, body string }{
		{"WHEN the text is missing THEN the request is invalid", `{}`},
		{"WHEN the text is null THEN the request is invalid", `{"text":null}`},
		{"WHEN the text is a number THEN the request is invalid", `{"text":7}`},
		{"WHEN the body is null THEN the request is invalid", `null`},
		{"WHEN the body is a list THEN the request is invalid", `["Why?"]`},
		{"WHEN the body is not JSON THEN the request is invalid", `Why?`},
		{"WHEN there is no body THEN the request is invalid", ``},
	}
	for _, tc := range bodies {
		t.Run(tc.name, func(t *testing.T) {
			server := newServer()
			opened := requestOpenRoom(t, server)

			rec := requestPostQuestion(server, opened.Code, tc.body)

			want := `{"message":"` + invalidRequestMessage + `"}`
			if rec.Code != http.StatusBadRequest || strings.TrimSpace(rec.Body.String()) != want {
				t.Errorf("got %d %s", rec.Code, rec.Body)
			}
			if stored := loadedQuestions(t, server, opened.Code); len(stored) != 0 {
				t.Errorf("stored %q", questionTexts(stored))
			}
		})
	}
}

func TestPostQuestion_UnknownRoom(t *testing.T) {
	tests := []struct {
		name, text, message string
		status              int
	}{
		{"WHEN the question is fine THEN the room is not found", "Why?", roomNotFoundMessage, http.StatusNotFound},
		{"WHEN the question is empty too THEN the invalid input is reported first", "", emptyQuestionMessage, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := requestPostQuestion(contractCheckedServer(t), "NOROOM", questionBody(tc.text))

			want := `{"message":"` + tc.message + `"}`
			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != want {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tc.status, want)
			}
		})
	}
}

func TestPostQuestion_Concurrently_EveryQuestionIsKeptOnceWhileTheRoomIsRead(t *testing.T) {
	const questionCount = 50
	server := contractCheckedServer(t)
	opened := requestOpenRoom(t, server)
	var group sync.WaitGroup

	for i := range questionCount {
		group.Go(func() {
			requestPostQuestion(server, opened.Code, questionBody("Question "+strconv.Itoa(i)))
			requestRoom(server, opened.Code, testBrowserID)
		})
	}
	group.Wait()

	loaded := loadedQuestions(t, server, opened.Code)
	ids := make([]string, len(loaded))
	for i, each := range loaded {
		ids[i] = each.ID
	}
	slices.Sort(ids)
	if len(loaded) != questionCount || len(slices.Compact(ids)) != questionCount {
		t.Errorf("%d questions with %d different ids, want %d", len(loaded), len(slices.Compact(ids)), questionCount)
	}
}
