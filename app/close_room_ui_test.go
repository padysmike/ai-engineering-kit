package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

const (
	// answerCloseWith answers the page's closing request itself.
	answerCloseWith = `(() => { const real = window.fetch; window.fetch = (path, options) => options.method === "PUT" ? Promise.resolve(new Response(JSON.stringify({ message: "Only the presenter can do this" }), { status: %d })) : real(path, options); return true })()`
	// loseCloseRequest fails closing like a lost network before the server gets it.
	loseCloseRequest = `(() => { const real = window.fetch; window.fetch = (path, options) => options.method === "PUT" ? Promise.reject(new TypeError("offline")) : real(path, options); return true })()`
	// loseCloseAnswer lets the server close the room and then loses its answer.
	loseCloseAnswer = `(() => { const real = window.fetch; window.fetch = (path, options) => options.method === "PUT" ? real(path, options).then(() => { throw new TypeError("offline") }) : real(path, options); return true })()`
	// failNextLoad fails the next load of the room like a lost network.
	failNextLoad = `(() => { const real = window.fetch; let left = 1; window.fetch = (path, options) => options.method === "GET" && left-- > 0 ? Promise.reject(new TypeError("offline")) : real(path, options); return true })()`
	// losePosts fails every post like a lost network.
	losePosts = `(() => { const real = window.fetch; window.fetch = (path, options) => options.method === "POST" ? Promise.reject(new TypeError("offline")) : real(path, options); return true })()`
)

// confirmClosing presses Close room and confirms.
func (p *page) confirmClosing() {
	p.click("close-button")
	p.click("close-confirm-button")
}

func (p *page) waitForFocus(testID string) {
	p.waitUntil("the focus is on "+testID, fmt.Sprintf(`document.activeElement?.dataset.testid === %q`, testID))
}

// participantAndKey joins a new room on one device and returns the key that
// closes it, for tests that close it without a presenter's tab.
func participantAndKey(t *testing.T) (*page, func()) {
	t.Helper()
	ui := startUI(t)
	response, err := http.Post(ui.url+"/api/rooms", "", nil)
	if err != nil {
		t.Fatalf("opening a room: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	var opened openedRoomResponse
	if err := json.NewDecoder(response.Body).Decode(&opened); err != nil {
		t.Fatalf("opening a room: %v", err)
	}
	participant := ui.visitor()
	participant.open("/#/rooms/" + opened.Code)
	participant.waitForText("room-code", opened.Code)
	return participant, func() { closeOverHTTP(t, ui, opened) }
}

func closeOverHTTP(t *testing.T, ui *uiServer, opened openedRoomResponse) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPut, ui.url+"/api/rooms/"+opened.Code+"/closed", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+opened.PresenterKey)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("closing the room: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("closing the room answered %d", response.StatusCode)
	}
}

func TestUI_CloseRoom_Cancel_ReturnsTheFocusAndKeepsTheRoomOpen(t *testing.T) {
	presenter, _ := openRoomInUI(startUI(t))
	presenter.click("close-button")
	presenter.waitForFocus("close-cancel-button")

	presenter.click("close-cancel-button")

	presenter.waitForFocus("close-button")
	if presenter.isVisible("close-confirm") || presenter.isVisible("closed-notice") {
		t.Error("want the confirmation gone and the room open")
	}
}

func TestUI_CloseRoom_Confirm_ShowsTheClosedRoomAndMovesTheFocus(t *testing.T) {
	presenter, _ := openRoomInUI(startUI(t))

	presenter.confirmClosing()

	presenter.waitForFocus("closed-notice")
	presenter.waitForText("empty-state", "No questions were asked in this room.")
	for _, gone := range []string{"close-button", "close-confirm", "form-closed", "question-input", "error"} {
		if presenter.isVisible(gone) {
			t.Errorf("%s is shown in the presenter's closed room", gone)
		}
	}
}

func TestUI_CloseRoom_RequestLost_KeepsTheConfirmationForAnotherTry(t *testing.T) {
	presenter, _ := openRoomInUI(startUI(t))
	presenter.evaluate(loseCloseRequest)

	presenter.confirmClosing()

	presenter.waitForText("error", "Could not reach the server")
	presenter.waitForFocus("close-confirm-button")
	if presenter.isVisible("closed-notice") {
		t.Error("the room is shown as closed")
	}
}

func TestUI_CloseRoom_AnswerLost_ReloadsAndShowsTheClosedRoom(t *testing.T) {
	presenter, _ := openRoomInUI(startUI(t))
	presenter.evaluate(loseCloseAnswer)

	presenter.confirmClosing()

	presenter.waitForFocus("closed-notice")
	if presenter.isVisible("close-confirm") {
		t.Error("the confirmation stays in a closed room")
	}
}

func TestUI_CloseRoom_ReloadFails_WaitsForReloadRoom(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	withoutLiveUpdates(presenter, code)
	presenter.evaluate(failNextLoad)
	presenter.confirmClosing()
	presenter.text("reload-room-button")
	if got := presenter.read(`String(document.querySelector('[data-testid="close-confirm-button"]').disabled)`); got != "true" {
		t.Fatalf("confirm disabled = %s before the room is loaded", got)
	}

	presenter.click("reload-room-button")

	presenter.text("closed-notice")
}

func TestUI_CloseRoom_KeyRefused_BecomesAParticipant(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	presenter.evaluate(fmt.Sprintf(answerCloseWith, http.StatusForbidden))

	presenter.confirmClosing()

	presenter.waitForFocus("presenter-lost")
	presenter.waitForText("error", "Only the presenter can do this")
	presenter.text("question-input")
	if presenter.isVisible("close-button") || presenter.isVisible("close-confirm") || presenter.stored("presenterKey:"+code) != "" {
		t.Error("want no presenter controls and no stored key")
	}
}

func TestUI_CloseRoom_KeyMissing_KeepsTheStoredKey(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	presenter.evaluate(fmt.Sprintf(answerCloseWith, http.StatusUnauthorized))

	presenter.confirmClosing()

	presenter.waitForText("error", "Only the presenter can do this")
	presenter.waitForFocus("close-confirm-button")
	if presenter.stored("presenterKey:"+code) == "" || presenter.isVisible("presenter-lost") {
		t.Error("want the key kept and the presenter view")
	}
}

func TestUI_ClosedRoom_PostFromAStalePage_KeepsTheDraftAsUnsent(t *testing.T) {
	participant, closeRoom := participantAndKey(t)
	withoutLiveUpdates(participant, participant.text("room-code"))
	closeRoom()
	participant.fill("question-input", "Too late?")

	participant.click("post-button")

	participant.waitForText("unsent-draft", "Too late?")
	participant.waitForFocus("closed-notice")
	participant.waitForText("error", "The room is closed")
	if got := participant.read(`document.getElementById("unsent-heading").hidden ? "" : document.getElementById("unsent-heading").textContent`); got != "Your question was not sent:" {
		t.Errorf("heading = %q", got)
	}
	if participant.isVisible("question-input") || !participant.isVisible("form-closed") {
		t.Error("want the form replaced")
	}
}

func TestUI_ClosedRoom_PostWithUnknownFate_SaysOnlyThatItMayNotBeSent(t *testing.T) {
	participant, closeRoom := participantAndKey(t)
	withoutLiveUpdates(participant, participant.text("room-code"))
	closeRoom()
	participant.evaluate(losePosts)
	participant.fill("question-input", "Did you get this?")

	participant.click("post-button")

	participant.waitForText("unsent-draft", "Did you get this?")
	participant.waitForText("post-status", "Your question may not have been sent.")
	participant.waitForFocus("closed-notice")
	if got := participant.read(`String(document.getElementById("unsent-heading").hidden)`); got != "true" {
		t.Errorf("the page also says that the question was not sent")
	}
}

func TestUI_ClosedRoom_Joining_ShowsNoFormAndNoDraft(t *testing.T) {
	participant, closeRoom := participantAndKey(t)
	closeRoom()

	participant.reload()

	participant.text("closed-notice")
	participant.waitForText("empty-state", "No questions were asked in this room.")
	if !participant.isVisible("form-closed") || participant.isVisible("question-input") || participant.isVisible("unsent-draft") {
		t.Error("want the explanation, no form and no draft")
	}
}
