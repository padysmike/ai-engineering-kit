package main

import "testing"

// limitedUI starts a UI whose server has both caps set to one.
func limitedUI(t *testing.T) (*uiServer, *roomStore) {
	t.Helper()
	ui := startUI(t)
	app := newClockedApp()
	ui.serveFrom(app)
	rooms := app.rooms.Load()
	rooms.maxRooms, rooms.maxQuestions = 1, 1
	return ui, rooms
}

func TestUI_Limits_FullServer_SaysSoAndLetsThePresenterTryAgain(t *testing.T) {
	ui, rooms := limitedUI(t)
	rooms.open()
	presenter := ui.visitor()
	presenter.open("/")
	presenter.waitForText("service-status", "ok")
	label := presenter.text("open-room-button")

	presenter.click("open-room-button")

	presenter.waitForText("error", serverFullMessage)
	presenter.waitForFocus("open-room-button")
	presenter.waitForText("open-room-button", label)
	if got := presenter.read(`String(document.querySelector('[data-testid="open-room-button"]').disabled)`); got != "false" {
		t.Errorf("disabled = %s", got)
	}
}

func TestUI_Limits_FullRoom_SaysSoAndKeepsTheDraft(t *testing.T) {
	ui, _ := limitedUI(t)
	code := openRoomOverHTTP(t, ui)
	postOverHTTP(t, ui, code, "Why Go?")
	participant := ui.visitor()
	participant.open("/#/rooms/" + code)
	participant.waitForText("room-code", code)
	participant.fill("question-input", "One too many?")

	participant.click("post-button")

	participant.waitForText("error", roomFullMessage)
	participant.waitUntil("the form is usable", `!document.querySelector('[data-testid="post-button"]').disabled`)
	if got := participant.value("question-input"); got != "One too many?" {
		t.Errorf("the draft is %q", got)
	}
	participant.waitForQuestions("Why Go?")
}
