package main

import (
	"net/http"
	"testing"
)

func fillRoomOn(t *testing.T, server http.Handler, code string, people int) {
	t.Helper()
	for joined := 1; joined < people; joined++ {
		var membership membershipResponse
		if status := serveJSON(t, server, http.MethodPost, "/api/rooms/"+code+"/participants", "", &membership); status != http.StatusCreated {
			t.Fatalf("join number %d: status %d, want %d", joined, status, http.StatusCreated)
		}
	}
}

func TestServer_FullRoomIsJoined_409RoomIsFull(t *testing.T) {
	server := contractCheckedServer(t)
	host := createRoomOn(t, server)
	fillRoomOn(t, server, host.RoomCode, maxPeopleInRoom)
	var refusal errorResponse

	status := serveJSON(t, server, http.MethodPost, "/api/rooms/"+host.RoomCode+"/participants", "", &refusal)

	if status != http.StatusConflict || refusal.Message != "This room is full: 67 people are already in it" {
		t.Errorf("joinRoom = %d %+v, want 409 with the room-full message", status, refusal)
	}
}
