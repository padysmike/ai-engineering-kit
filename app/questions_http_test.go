package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// askOn sends body to askQuestion and decodes the answer into into.
func askOn(t *testing.T, server http.Handler, code, token, body string, into any) int {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/api/rooms/"+code+"/questions", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if err := json.Unmarshal(response.Body.Bytes(), into); err != nil {
		t.Fatalf("askQuestion: decoding %q: %v", response.Body.String(), err)
	}
	return response.Code
}

func questionBody(t *testing.T, text string) string {
	t.Helper()
	body, err := json.Marshal(newQuestionRequest{Text: text})
	if err != nil {
		t.Fatal(err)
	}
	return string(body)
}

func TestServer_QuestionIsAsked_RoomListsItForEveryParticipant(t *testing.T) {
	server := contractCheckedServer(t)
	host := createRoomOn(t, server)
	var joined membershipResponse
	serveJSON(t, server, http.MethodPost, "/api/rooms/"+host.RoomCode+"/participants", "", &joined)
	var asked questionResponse
	var room roomResponse

	askStatus := askOn(t, server, host.RoomCode, joined.ParticipantToken, questionBody(t, "  Will the slides be shared? "), &asked)
	roomStatus := serveJSON(t, server, http.MethodGet, "/api/rooms/"+host.RoomCode, host.ParticipantToken, &room)

	want := questionResponse{ID: "q1", Text: "Will the slides be shared?", Upvotes: 0}
	if askStatus != http.StatusCreated || asked != want {
		t.Errorf("askQuestion = %d %+v, want 201 %+v", askStatus, asked, want)
	}
	if roomStatus != http.StatusOK || len(room.Questions) != 1 || room.Questions[0] != want {
		t.Errorf("getRoom = %d %+v, want 200 with the one question %+v", roomStatus, room, want)
	}
}

func TestServer_QuestionRefusals(t *testing.T) {
	server := contractCheckedServer(t)
	room := createRoomOn(t, server)
	otherRoom := createRoomOn(t, server)
	tests := []struct {
		name        string
		code, token string
		body        string
		wantStatus  int
		wantMessage string
	}{
		{"WHEN the text is only spaces THEN 400 Write a question first", room.RoomCode, room.ParticipantToken, questionBody(t, "   "), http.StatusBadRequest, "Write a question first"},
		{"WHEN the text has 281 characters THEN 400 A question can have at most 280 characters", room.RoomCode, room.ParticipantToken, questionBody(t, strings.Repeat("a", 281)), http.StatusBadRequest, "A question can have at most 280 characters"},
		{"WHEN the body is larger than 64 KiB THEN 400 The question could not be read", room.RoomCode, room.ParticipantToken, questionBody(t, strings.Repeat("a", 70<<10)), http.StatusBadRequest, "The question could not be read"},
		{"WHEN there is no token THEN 401 Join the room first", room.RoomCode, "", questionBody(t, "Hello?"), http.StatusUnauthorized, "Join the room first"},
		{"WHEN the token belongs to another room THEN 401 Join the room first", room.RoomCode, otherRoom.ParticipantToken, questionBody(t, "Hello?"), http.StatusUnauthorized, "Join the room first"},
		{"WHEN the room does not exist THEN 404 Room not found", "ZZZZZZ", room.ParticipantToken, questionBody(t, "Hello?"), http.StatusNotFound, "Room not found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var refusal errorResponse

			status := askOn(t, server, tc.code, tc.token, tc.body, &refusal)

			if status != tc.wantStatus || refusal.Message != tc.wantMessage {
				t.Errorf("got %d %q, want %d %q", status, refusal.Message, tc.wantStatus, tc.wantMessage)
			}
		})
	}
	var read roomResponse
	if serveJSON(t, server, http.MethodGet, "/api/rooms/"+room.RoomCode, room.ParticipantToken, &read); len(read.Questions) != 0 {
		t.Errorf("room has %d questions after only refusals, want 0", len(read.Questions))
	}
}

// A body that is not JSON breaks the contract's request schema, so this test
// talks to the server without the contract check.
func TestServer_QuestionBodyIsNotJSON_400QuestionCouldNotBeRead(t *testing.T) {
	server := newServer()
	room := createRoomOn(t, server)
	var refusal errorResponse

	status := askOn(t, server, room.RoomCode, room.ParticipantToken, "not json", &refusal)

	if status != http.StatusBadRequest || refusal.Message != "The question could not be read" {
		t.Errorf("got %d %q, want 400 %q", status, refusal.Message, "The question could not be read")
	}
}
