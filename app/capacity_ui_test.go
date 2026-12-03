package main

import (
	"net/http"
	"testing"
)

func joinOverHTTP(t *testing.T, ui *uiServer, code string) {
	t.Helper()
	response, err := http.Post(ui.url+"/api/rooms/"+code+"/participants", "application/json", nil)
	if err != nil {
		t.Fatalf("joining %s: %v", code, err)
	}
	if err := response.Body.Close(); err != nil {
		t.Fatalf("joining %s: %v", code, err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("joining %s: status %d, want %d", code, response.StatusCode, http.StatusCreated)
	}
}

func TestUI_Start_ParticipantJoinsFullRoom_SeesRoomFullMessage(t *testing.T) {
	ui := startUI(t)
	host, code := createRoomInUI(t, ui)
	for range maxPeopleInRoom - 1 {
		joinOverHTTP(t, ui, code)
	}
	host.waitForText("participant-count", "67")
	participant := ui.visitor()
	participant.open("/")

	participant.fill("room-code-input", code)
	participant.click("join-room")

	participant.waitForText("error", "This room is full: 67 people are already in it")
	if !participant.isVisible("join-room") {
		t.Error("the start screen is not shown after the refusal")
	}
}
