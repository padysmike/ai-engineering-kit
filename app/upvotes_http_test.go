package main

import (
	"net/http"
	"testing"
)

func upvotePath(code, questionID string) string {
	return "/api/rooms/" + code + "/questions/" + questionID + "/upvotes"
}

func joinOn(t *testing.T, server http.Handler, code string) membershipResponse {
	t.Helper()
	var joined membershipResponse
	if status := serveJSON(t, server, http.MethodPost, "/api/rooms/"+code+"/participants", "", &joined); status != http.StatusCreated {
		t.Fatalf("joinRoom status = %d, want %d", status, http.StatusCreated)
	}
	return joined
}

func askOrFail(t *testing.T, server http.Handler, code, token, text string) questionResponse {
	t.Helper()
	var asked questionResponse
	if status := askOn(t, server, code, token, questionBody(t, text), &asked); status != http.StatusCreated {
		t.Fatalf("askQuestion %q status = %d, want %d", text, status, http.StatusCreated)
	}
	return asked
}

func TestServer_NewerQuestionIsUpvoted_ItIsCountedAndListedFirst(t *testing.T) {
	server := contractCheckedServer(t)
	host := createRoomOn(t, server)
	participant := joinOn(t, server, host.RoomCode)
	askOrFail(t, server, host.RoomCode, host.ParticipantToken, "Older question")
	newer := askOrFail(t, server, host.RoomCode, host.ParticipantToken, "Newer question")
	var upvoted questionResponse
	var room roomResponse

	status := serveJSON(t, server, http.MethodPost, upvotePath(host.RoomCode, newer.ID), participant.ParticipantToken, &upvoted)
	serveJSON(t, server, http.MethodGet, "/api/rooms/"+host.RoomCode, host.ParticipantToken, &room)

	want := questionResponse{ID: newer.ID, Text: "Newer question", Upvotes: 1}
	if status != http.StatusOK || upvoted != want {
		t.Errorf("upvoteQuestion = %d %+v, want 200 %+v", status, upvoted, want)
	}
	if len(room.Questions) != 2 || room.Questions[0] != want || room.Questions[1].Text != "Older question" {
		t.Errorf("getRoom questions = %+v, want %+v first and then Older question", room.Questions, want)
	}
}

func TestServer_UpvoteRefusals(t *testing.T) {
	server := contractCheckedServer(t)
	room := createRoomOn(t, server)
	otherRoom := createRoomOn(t, server)
	question := askOrFail(t, server, room.RoomCode, room.ParticipantToken, "Only question")
	var first questionResponse
	if status := serveJSON(t, server, http.MethodPost, upvotePath(room.RoomCode, question.ID), room.ParticipantToken, &first); status != http.StatusOK {
		t.Fatalf("first upvote status = %d, want 200", status)
	}
	tests := []struct {
		name        string
		path, token string
		wantStatus  int
		wantMessage string
	}{
		{"WHEN the participant upvotes again THEN 409 You have already upvoted this question", upvotePath(room.RoomCode, question.ID), room.ParticipantToken, http.StatusConflict, "You have already upvoted this question"},
		{"WHEN the question does not exist THEN 404 Question not found", upvotePath(room.RoomCode, "q9"), room.ParticipantToken, http.StatusNotFound, "Question not found"},
		{"WHEN the room does not exist THEN 404 Room not found", upvotePath("ZZZZZZ", question.ID), room.ParticipantToken, http.StatusNotFound, "Room not found"},
		{"WHEN there is no token THEN 401 Join the room first", upvotePath(room.RoomCode, question.ID), "", http.StatusUnauthorized, "Join the room first"},
		{"WHEN the token belongs to another room THEN 401 Join the room first", upvotePath(room.RoomCode, question.ID), otherRoom.ParticipantToken, http.StatusUnauthorized, "Join the room first"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var refusal errorResponse

			status := serveJSON(t, server, http.MethodPost, tc.path, tc.token, &refusal)

			if status != tc.wantStatus || refusal.Message != tc.wantMessage {
				t.Errorf("got %d %q, want %d %q", status, refusal.Message, tc.wantStatus, tc.wantMessage)
			}
		})
	}
	var read roomResponse
	if serveJSON(t, server, http.MethodGet, "/api/rooms/"+room.RoomCode, room.ParticipantToken, &read); read.Questions[0].Upvotes != 1 {
		t.Errorf("question has %d upvotes after only refusals, want 1", read.Questions[0].Upvotes)
	}
}
