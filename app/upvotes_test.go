package main

import (
	"errors"
	"slices"
	"sync"
	"testing"
)

func askAll(t *testing.T, store *roomStore, code, token string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if _, err := store.ask(code, token, text); err != nil {
			t.Fatalf("asking %q: %v", text, err)
		}
	}
}

func joinMany(t *testing.T, store *roomStore, code string, count int) []string {
	t.Helper()
	tokens := make([]string, count)
	for i := range tokens {
		token, err := store.join(code)
		if err != nil {
			t.Fatal(err)
		}
		tokens[i] = token
	}
	return tokens
}

func TestRoomStore_Upvote(t *testing.T) {
	tests := []struct {
		name         string
		upvoteBefore bool
		questionID   string
		wantUpvotes  int
		wantErr      error
	}{
		{"WHEN a participant upvotes a question THEN it has 1 upvote", false, "q1", 1, nil},
		{"WHEN the participant upvotes it again THEN it is refused as already upvoted AND it keeps 1 upvote", true, "q1", 1, errAlreadyUpvoted},
		{"WHEN the question does not exist THEN it is refused as question not found", false, "q9", 0, errQuestionMissing},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestRoomStore()
			code, host := store.create()
			askAll(t, store, code, host, "Only question")
			if tc.upvoteBefore {
				if _, err := store.upvote(code, host, "q1"); err != nil {
					t.Fatal(err)
				}
			}

			_, err := store.upvote(code, host, tc.questionID)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("upvote error = %v, want %v", err, tc.wantErr)
			}
			questions, _ := store.questions(code, host)
			if questions[0].upvotes != tc.wantUpvotes {
				t.Errorf("question has %d upvotes, want %d", questions[0].upvotes, tc.wantUpvotes)
			}
		})
	}
}

func TestRoomStore_UpvoteWithoutMembership_IsRefused(t *testing.T) {
	store := newTestRoomStore()
	code, host := store.create()
	askAll(t, store, code, host, "Only question")
	_, otherToken := store.create()
	tests := []struct {
		name        string
		code, token string
		wantErr     error
	}{
		{"WHEN the room does not exist THEN room not found", "ZZZZZZ", host, errRoomNotFound},
		{"WHEN the token belongs to another room THEN not a participant", code, otherToken, errNotAParticipant},
		{"WHEN there is no token THEN not a participant", code, "", errNotAParticipant},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := store.upvote(tc.code, tc.token, "q1")

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("upvote error = %v, want %v", err, tc.wantErr)
			}
		})
	}
	if questions, _ := store.questions(code, host); questions[0].upvotes != 0 {
		t.Errorf("question has %d upvotes after only refusals, want 0", questions[0].upvotes)
	}
}

func TestRoomStore_QuestionsAreUpvoted_MostUpvotedComeFirstAndTiesKeepAskedOrder(t *testing.T) {
	store := newTestRoomStore()
	code, host := store.create()
	askAll(t, store, code, host, "First", "Second", "Third", "Fourth")
	voters := joinMany(t, store, code, 2)
	upvotes := []struct{ token, questionID string }{
		{voters[0], "q3"}, {voters[1], "q3"}, {voters[0], "q2"}, {voters[1], "q4"},
	}
	for _, u := range upvotes {
		if _, err := store.upvote(code, u.token, u.questionID); err != nil {
			t.Fatal(err)
		}
	}

	questions, err := store.questions(code, host)

	want := []questionSnapshot{
		{id: "q3", text: "Third", upvotes: 2},
		{id: "q2", text: "Second", upvotes: 1},
		{id: "q4", text: "Fourth", upvotes: 1},
		{id: "q1", text: "First", upvotes: 0},
	}
	if err != nil || !slices.Equal(questions, want) {
		t.Errorf("questions = %+v, %v; want %+v", questions, err, want)
	}
}

// Upvote once is a read-decide-write; this test fails under -race, or with a
// count above one per participant, if it ever leaves the store's lock.
func TestRoomStore_ConcurrentUpvotes_EachParticipantCountsOnce(t *testing.T) {
	const participants, attemptsEach = 20, 5
	store := newTestRoomStore()
	code, host := store.create()
	askAll(t, store, code, host, "Popular question")
	voters := joinMany(t, store, code, participants)
	var wg sync.WaitGroup
	results := make(chan error, participants*attemptsEach)

	for _, token := range voters {
		for range attemptsEach {
			wg.Add(1)
			go func() {
				defer wg.Done()
				_, err := store.upvote(code, token, "q1")
				results <- err
			}()
		}
	}
	wg.Wait()
	close(results)

	counted := 0
	for err := range results {
		switch {
		case err == nil:
			counted++
		case !errors.Is(err, errAlreadyUpvoted):
			t.Errorf("upvote error = %v, want nil or %v", err, errAlreadyUpvoted)
		}
	}
	questions, _ := store.questions(code, host)
	if counted != participants || questions[0].upvotes != participants {
		t.Errorf("%d upvotes accepted, question shows %d; want %d for both", counted, questions[0].upvotes, participants)
	}
}
