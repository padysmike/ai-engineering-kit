package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func serveJSON(t *testing.T, server http.Handler, method, path, token string, into any) int {
	t.Helper()
	request := httptest.NewRequest(method, path, nil)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()

	server.ServeHTTP(response, request)

	if err := json.Unmarshal(response.Body.Bytes(), into); err != nil {
		t.Fatalf("%s %s: decoding %q: %v", method, path, response.Body.String(), err)
	}
	return response.Code
}

func createRoomOn(t *testing.T, server http.Handler) membershipResponse {
	t.Helper()
	var created membershipResponse
	if status := serveJSON(t, server, http.MethodPost, "/api/rooms", "", &created); status != http.StatusCreated {
		t.Fatalf("createRoom status = %d, want %d", status, http.StatusCreated)
	}
	return created
}

func TestServer_RoomIsCreatedAndJoined_RoomCountsBothPeople(t *testing.T) {
	server := contractCheckedServer(t)
	host := createRoomOn(t, server)
	var joined membershipResponse
	var room roomResponse

	joinStatus := serveJSON(t, server, http.MethodPost, "/api/rooms/"+host.RoomCode+"/participants", "", &joined)
	roomStatus := serveJSON(t, server, http.MethodGet, "/api/rooms/"+host.RoomCode, joined.ParticipantToken, &room)

	if joinStatus != http.StatusCreated || joined.RoomCode != host.RoomCode || joined.ParticipantToken == host.ParticipantToken {
		t.Errorf("joinRoom = %d %+v, want 201 into %s with a new token", joinStatus, joined, host.RoomCode)
	}
	if roomStatus != http.StatusOK || room.RoomCode != host.RoomCode || room.Participants != 2 {
		t.Errorf("getRoom = %d %+v, want 200 with 2 participants", roomStatus, room)
	}
}

func TestServer_RoomRefusals(t *testing.T) {
	server := contractCheckedServer(t)
	room := createRoomOn(t, server)
	otherRoom := createRoomOn(t, server)
	tests := []struct {
		name        string
		method      string
		path, token string
		wantStatus  int
		wantMessage string
	}{
		{"WHEN a participant joins an unknown code THEN 404 Room not found", http.MethodPost, "/api/rooms/ZZZZZZ/participants", "", http.StatusNotFound, "Room not found"},
		{"WHEN an unknown room is read THEN 404 Room not found", http.MethodGet, "/api/rooms/ZZZZZZ", room.ParticipantToken, http.StatusNotFound, "Room not found"},
		{"WHEN a room is read without a token THEN 401 Join the room first", http.MethodGet, "/api/rooms/" + room.RoomCode, "", http.StatusUnauthorized, "Join the room first"},
		{"WHEN a room is read with another room's token THEN 401 Join the room first", http.MethodGet, "/api/rooms/" + room.RoomCode, otherRoom.ParticipantToken, http.StatusUnauthorized, "Join the room first"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var refusal errorResponse

			status := serveJSON(t, server, tc.method, tc.path, tc.token, &refusal)

			if status != tc.wantStatus || refusal.Message != tc.wantMessage {
				t.Errorf("got %d %q, want %d %q", status, refusal.Message, tc.wantStatus, tc.wantMessage)
			}
		})
	}
}
