package main

import (
	"fmt"
	"testing"
)

const (
	// holdPosts keeps a post from leaving the page until releasePost is called.
	holdPosts      = `(() => { const real = window.fetch; window.fetch = (path, options) => options.method === "POST" ? new Promise(resolve => { window.releasePost = () => resolve(real(path, options)) }) : real(path, options); return true })()`
	unsentHeading  = `document.getElementById("unsent-heading").hidden ? "" : document.getElementById("unsent-heading").textContent`
	postStatusText = `document.querySelector('[data-testid="post-status"]').textContent`
	// standsAboveBackHome compares the order in the page and on the screen.
	standsAboveBackHome = `(() => { const find = id => document.querySelector('[data-testid="' + id + '"]'); const element = find(%q), button = find("back-home-button"); return String(Boolean(element.compareDocumentPosition(button) & Node.DOCUMENT_POSITION_FOLLOWING) && element.getBoundingClientRect().bottom <= button.getBoundingClientRect().top) })()`
)

// participantInClockedRoom opens a room on an app with a movable clock and
// joins it on one device.
func participantInClockedRoom(t *testing.T) (*page, *clockedApp, string) {
	t.Helper()
	ui, app := startUI(t), newClockedApp()
	ui.serveFrom(app)
	opened := app.rooms.Load().open()
	participant := ui.visitor()
	participant.open("/#/rooms/" + opened.code)
	participant.waitForText("room-code", opened.code)
	return participant, app, opened.code
}

func TestUI_ExpiredRoom_OpenPage_TurnsToNotFound(t *testing.T) {
	participant, app, _ := participantInClockedRoom(t)

	app.expireRooms()

	participant.text("room-not-found")
	for _, gone := range []string{"room-code", "question-input", "form-closed", "unsent-draft", "empty-state"} {
		if participant.isVisible(gone) {
			t.Errorf("Not found shows %s", gone)
		}
	}
}

func TestUI_ExpiredRoom_Draft_StaysAsNotSent(t *testing.T) {
	participant, app, _ := participantInClockedRoom(t)
	participant.fill("question-input", "Never sent?")

	app.expireRooms()

	participant.waitForText("unsent-draft", "Never sent?")
	if got := participant.read(unsentHeading); got != "Your question was not sent:" {
		t.Errorf("heading = %q", got)
	}
	if got := participant.read(postStatusText); got != "" {
		t.Errorf("status = %q, want none", got)
	}
}

// Leaving discards the draft, so it has to be seen before the button that does.
func TestUI_ExpiredRoom_Draft_StandsAboveTheButtonThatLeaves(t *testing.T) {
	participant, app, _ := participantInClockedRoom(t)
	participant.fill("question-input", "Copy me first?")

	app.expireRooms()

	participant.waitForText("unsent-draft", "Copy me first?")
	for _, above := range []string{"post-status", "unsent-draft"} {
		if got := participant.read(fmt.Sprintf(standsAboveBackHome, above)); got != "true" {
			t.Errorf("%s is not above the button back home", above)
		}
	}
}

func TestUI_ExpiredRoom_PostWithUnknownFate_SaysItMayNotHaveBeenSent(t *testing.T) {
	participant, app, _ := participantInClockedRoom(t)
	participant.evaluate(losePosts)
	participant.fill("question-input", "Did you get this?")
	participant.click("post-button")
	participant.waitForText("post-status", "Your question may not have been sent. Check the list before you send it again.")

	app.expireRooms()

	participant.text("room-not-found")
	participant.waitForText("unsent-draft", "Did you get this?")
	participant.waitForText("post-status", "Your question may not have been sent.")
	if got := participant.read(unsentHeading); got != "" {
		t.Errorf("heading = %q, want none", got)
	}
}

func TestUI_ExpiredRoom_PendingPost_IsNotCalledUnsentBeforeItsAnswer(t *testing.T) {
	participant, app, _ := participantInClockedRoom(t)
	participant.evaluate(holdPosts)
	participant.fill("question-input", "Still on its way?")
	participant.click("post-button")
	app.expireRooms()
	participant.text("room-not-found")
	if participant.isVisible("unsent-draft") {
		t.Error("the text is called unsent while its post is pending")
	}

	participant.evaluate(`(() => { window.releasePost(); return true })()`)

	participant.waitForText("unsent-draft", "Still on its way?")
	if got := participant.read(unsentHeading); got != "Your question was not sent:" {
		t.Errorf("heading = %q", got)
	}
}

func TestUI_ExpiredRoom_LeavingForAnotherRoom_StartsWithoutTheDraft(t *testing.T) {
	participant, app, _ := participantInClockedRoom(t)
	participant.fill("question-input", "Left behind?")
	app.expireRooms()
	participant.waitForText("unsent-draft", "Left behind?")
	next := app.rooms.Load().open()

	participant.click("back-home-button")
	participant.open("/#/rooms/" + next.code)
	participant.waitForText("room-code", next.code)

	if participant.isVisible("unsent-draft") || participant.value("question-input") != "" {
		t.Error("the draft of the deleted room is still there")
	}
	if got := participant.read(`String(document.querySelector('[data-testid="room-not-found"]').contains(document.querySelector('[data-testid="post-status"]')))`); got != "false" {
		t.Error("post-status is still part of Not found")
	}
}
