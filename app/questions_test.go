package main

import (
	"errors"
	"strings"
	"testing"
)

func TestRoomStore_Ask(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		wantText string
		wantErr  error
	}{
		{"WHEN the text has spaces around it THEN the question keeps the trimmed text", "  Will the slides be shared?\n", "Will the slides be shared?", nil},
		{"WHEN the text has 1 character THEN the question is added", "?", "?", nil},
		{"WHEN the text has 280 characters THEN the question is added", strings.Repeat("a", 280), strings.Repeat("a", 280), nil},
		{"WHEN the text has 280 characters of two bytes each THEN the question is added", strings.Repeat("ž", 280), strings.Repeat("ž", 280), nil},
		{"WHEN the text has 280 characters and spaces around them THEN the question is added", " " + strings.Repeat("a", 280) + " ", strings.Repeat("a", 280), nil},
		{"WHEN the text is empty THEN it is refused as empty", "", "", errQuestionEmpty},
		{"WHEN the text is only spaces THEN it is refused as empty", " \t\n ", "", errQuestionEmpty},
		{"WHEN the text has 281 characters THEN it is refused as too long", strings.Repeat("a", 281), "", errQuestionTooLong},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestRoomStore()
			code, token := store.create()

			asked, err := store.ask(code, token, tc.text)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ask error = %v, want %v", err, tc.wantErr)
			}
			questions, _ := store.questions(code, token)
			if tc.wantErr != nil {
				if len(questions) != 0 {
					t.Errorf("room has %d questions after a refusal, want 0", len(questions))
				}
				return
			}
			want := questionSnapshot{id: "q1", text: tc.wantText, upvotes: 0}
			if asked != want || len(questions) != 1 || questions[0] != want {
				t.Errorf("ask = %+v, questions = %+v; want one question %+v", asked, questions, want)
			}
		})
	}
}

func TestRoomStore_SeveralQuestionsAreAsked_RoomListsThemInOrderWithTheirOwnIDs(t *testing.T) {
	store := newTestRoomStore()
	code, host := store.create()
	participant, _ := store.join(code)

	if _, err := store.ask(code, host, "First"); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ask(code, participant, "Second"); err != nil {
		t.Fatal(err)
	}

	questions, err := store.questions(code, participant)
	want := []questionSnapshot{{id: "q1", text: "First"}, {id: "q2", text: "Second"}}
	if err != nil || len(questions) != 2 || questions[0] != want[0] || questions[1] != want[1] {
		t.Errorf("questions = %+v, %v; want %+v", questions, err, want)
	}
}

func TestRoomStore_AskOrReadQuestionsWithoutMembership_IsRefused(t *testing.T) {
	store := newTestRoomStore()
	code, _ := store.create()
	otherCode, otherToken := store.create()
	tests := []struct {
		name        string
		code, token string
		wantErr     error
	}{
		{"WHEN the room does not exist THEN room not found", "ZZZZZZ", otherToken, errRoomNotFound},
		{"WHEN the token belongs to another room THEN not a participant", code, otherToken, errNotAParticipant},
		{"WHEN there is no token THEN not a participant", code, "", errNotAParticipant},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, askErr := store.ask(tc.code, tc.token, "Hello?")
			_, readErr := store.questions(tc.code, tc.token)

			if !errors.Is(askErr, tc.wantErr) || !errors.Is(readErr, tc.wantErr) {
				t.Errorf("ask error = %v, questions error = %v; want %v", askErr, readErr, tc.wantErr)
			}
		})
	}
	if questions, _ := store.questions(otherCode, otherToken); len(questions) != 0 {
		t.Errorf("the other room has %d questions, want 0", len(questions))
	}
}
