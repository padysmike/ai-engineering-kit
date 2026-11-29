package main

import (
	"fmt"
	"regexp"
	"strings"
	"testing"
)

const (
	// failRequestsTo makes the page's next requests to a path fail like a lost
	// network, as many times as asked.
	failRequestsTo = `(() => { const real = window.fetch; let left = %d; window.fetch = (path, options) => path.startsWith(%q) && left-- > 0 ? Promise.reject(new TypeError("offline")) : real(path, options); return true })()`
	neverAnswer    = `(() => { window.fetch = () => new Promise(() => {}); return true })()`
	// failLater makes every request fail like a lost network, late enough for
	// the browser to take the focus from a disabled or hidden button first.
	failLater      = `(() => { window.fetch = () => new Promise((_, reject) => setTimeout(() => reject(new TypeError("offline")), 300)); return true })()`
	focusElement   = `(() => { document.querySelector('[data-testid=%q]').focus(); return true })()`
	recordRequests = `(() => { const real = window.fetch; window.requested = []; window.fetch = (path, options) => { window.requested.push(path); return real(path, options) }; return true })()`
)

// openRoomInUI opens a room on a new device and returns its page and code.
func openRoomInUI(ui *uiServer) (*page, string) {
	presenter := ui.visitor()
	presenter.open("/")
	presenter.click("open-room-button")
	return presenter, presenter.text("room-code")
}

func TestUI_Home_OpenRoom_ShowsThePresentersEmptyRoom(t *testing.T) {
	ui := startUI(t)

	presenter, code := openRoomInUI(ui)

	if got, want := presenter.text("empty-state"), "No questions yet. Share the QR code or the room code."; got != want {
		t.Errorf("empty state = %q, want %q", got, want)
	}
	if !presenter.isVisible("presenter-notice") || !strings.HasSuffix(presenter.location(), "/#/rooms/"+code) {
		t.Errorf("not the presenter's room: %s", presenter.location())
	}
	key := presenter.stored("presenterKey:" + code)
	if key == "" || strings.Contains(presenter.location(), key) || strings.Contains(presenter.read(`document.body.textContent`), key) {
		t.Error("the presenter key must be stored and never shown")
	}
}

func TestUI_Home_EnterWithLowercaseAndSpaces_JoinsAsParticipant(t *testing.T) {
	ui := startUI(t)
	_, code := openRoomInUI(ui)
	participant := ui.visitor()
	participant.open("/")

	participant.fill("code-input", " "+strings.ToLower(code)+" \r")

	participant.waitForText("room-code", code)
	if !strings.HasSuffix(participant.location(), "/#/rooms/"+code) {
		t.Errorf("address = %s", participant.location())
	}
	if got, want := participant.text("empty-state"), "No questions yet. Ask the first one."; got != want {
		t.Errorf("empty state = %q, want %q", got, want)
	}
	if participant.isVisible("presenter-notice") {
		t.Error("a participant sees the presenter notice")
	}
}

func TestUI_Room_AddressInLowercase_IsReplacedWithTheRoomsCode(t *testing.T) {
	ui := startUI(t)
	_, code := openRoomInUI(ui)
	participant := ui.visitor()

	participant.open("/#/rooms/" + strings.ToLower(code))

	participant.waitForText("room-code", code)
	if !strings.HasSuffix(participant.location(), "/#/rooms/"+code) {
		t.Errorf("address = %s", participant.location())
	}
}

func TestUI_Room_Reload_KeepsThePresenterAndTheBrowserID(t *testing.T) {
	ui := startUI(t)
	presenter, code := openRoomInUI(ui)
	presenter.text("presenter-notice")
	idBefore := presenter.stored("browserId")

	presenter.reload()

	presenter.waitForText("room-code", code)
	if !presenter.isVisible("presenter-notice") {
		t.Error("the presenter view is gone after a reload")
	}
	uuid := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if after := presenter.stored("browserId"); after != idBefore || !uuid.MatchString(after) {
		t.Errorf("browser id %q, then %q", idBefore, after)
	}
}

func TestUI_RoomNotFound_BackButton_FocusesTheCodeField(t *testing.T) {
	ui := startUI(t)
	visitor := ui.visitor()
	visitor.open("/#/rooms/NOROOM")
	visitor.text("room-not-found")
	if visitor.isVisible("room-code") || visitor.isVisible("error") {
		t.Error("Not found must show neither a room nor the error element")
	}

	visitor.click("back-home-button")

	visitor.waitForText("service-status", "ok")
	if got := visitor.focusedTestID(); got != "code-input" {
		t.Errorf("focus is on %q, want code-input", got)
	}
}

func TestUI_Room_NotFound_ForgetsTheStoredPresenterKey(t *testing.T) {
	ui := startUI(t)
	visitor := ui.visitor()
	visitor.open("/")
	visitor.evaluate(`(() => { localStorage.setItem("presenterKey:NOROOM", "stale"); return true })()`)

	visitor.open("/#/rooms/noroom")

	visitor.text("room-not-found")
	if got := visitor.stored("presenterKey:NOROOM"); got != "" {
		t.Errorf("stored key = %q, want none", got)
	}
}

func TestUI_Routes_UnusualAddresses(t *testing.T) {
	tests := []struct{ name, address, shows string }{
		{"WHEN the route is unknown THEN the home screen is shown", "/#/elsewhere", "open-room-button"},
		{"WHEN the code is badly encoded THEN the room is not found", "/#/rooms/%", "room-not-found"},
		{"WHEN the code holds a slash THEN the room is not found", "/#/rooms/a%2Fb", "room-not-found"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			visitor := startUI(t).visitor()

			visitor.open(tc.address)

			visitor.text(tc.shows)
		})
	}
}

func TestUI_Home_OpenRoomPending_DisablesTheButton(t *testing.T) {
	visitor := startUI(t).visitor()
	visitor.open("/")
	visitor.waitForText("service-status", "ok")
	visitor.evaluate(neverAnswer)

	visitor.click("open-room-button")

	visitor.waitForText("open-room-button", "Opening…")
	if got := visitor.read(`String(document.querySelector('[data-testid="open-room-button"]').disabled)`); got != "true" {
		t.Errorf("disabled = %s", got)
	}
}

func TestUI_Home_OpenRoomFails_ShowsADismissableError(t *testing.T) {
	visitor := startUI(t).visitor()
	visitor.open("/")
	visitor.waitForText("service-status", "ok")
	visitor.evaluate(fmt.Sprintf(failRequestsTo, 1, "/api/rooms"))

	visitor.click("open-room-button")

	visitor.waitForText("error", "Could not reach the server")
	visitor.waitForText("open-room-button", "Open a room")
	visitor.click("error-dismiss")
	if visitor.isVisible("error") || visitor.isVisible("error-dismiss") {
		t.Error("the error stays after Dismiss")
	}
}

func TestUI_Room_LoadFails_RetryShowsTheRoom(t *testing.T) {
	ui := startUI(t)
	_, code := openRoomInUI(ui)
	participant := ui.visitor()
	participant.open("/")
	participant.waitForText("service-status", "ok")
	participant.evaluate(fmt.Sprintf(failRequestsTo, 1, "/api/rooms/"))
	participant.fill("code-input", code+"\r")
	participant.waitForText("error", "Could not reach the server")

	participant.click("retry-button")

	participant.waitForText("room-code", code)
	if participant.isVisible("error") || participant.isVisible("retry-button") {
		t.Error("the failure stays on screen after a successful retry")
	}
}

func TestUI_Home_CodeWithOtherCharacters_IsNotFoundWithoutARequest(t *testing.T) {
	visitor := startUI(t).visitor()
	visitor.open("/")
	visitor.waitForText("service-status", "ok")
	visitor.evaluate(recordRequests)

	visitor.fill("code-input", "a/b\r")

	visitor.text("room-not-found")
	if got := visitor.read(`window.requested.filter(path => path.startsWith("/api/")).join()`); got != "" {
		t.Errorf("requested %s, want no request", got)
	}
}

func TestUI_Home_OpenRoomFails_FocusReturnsUnlessThePersonMovedOn(t *testing.T) {
	tests := []struct{ name, movesTo, wantFocus string }{
		{"WHEN the focus stayed on the button THEN it returns there", "", "open-room-button"},
		{"WHEN the person moved to the code field THEN the focus stays there", "code-input", "code-input"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			visitor := startUI(t).visitor()
			visitor.open("/")
			visitor.waitForText("service-status", "ok")
			visitor.evaluate(failLater)
			visitor.evaluate(fmt.Sprintf(focusElement, "open-room-button"))

			visitor.click("open-room-button")
			if tc.movesTo != "" {
				visitor.evaluate(fmt.Sprintf(focusElement, tc.movesTo))
			}

			visitor.waitForText("error", "Could not reach the server")
			if got := visitor.focusedTestID(); got != tc.wantFocus {
				t.Errorf("focus is on %q, want %q", got, tc.wantFocus)
			}
		})
	}
}

func TestUI_Room_RetryFailsAgain_FocusReturnsToRetry(t *testing.T) {
	visitor := startUI(t).visitor()
	visitor.open("/")
	visitor.waitForText("service-status", "ok")
	visitor.evaluate(failLater)
	visitor.fill("code-input", "NOROOM\r")
	visitor.text("retry-button")

	visitor.click("retry-button")

	visitor.text("retry-button")
	if got := visitor.focusedTestID(); got != "retry-button" {
		t.Errorf("focus is on %q, want retry-button", got)
	}
}

func TestUI_Room_LoadFailsAndErrorIsDismissed_TheExplanationStays(t *testing.T) {
	visitor := startUI(t).visitor()
	visitor.open("/")
	visitor.waitForText("service-status", "ok")
	visitor.evaluate(fmt.Sprintf(failRequestsTo, 1, "/api/rooms/"))
	visitor.fill("code-input", "NOROOM\r")
	visitor.waitForText("error", "Could not reach the server")

	visitor.click("error-dismiss")

	if got := visitor.text("load-failed"); !strings.Contains(got, "The room could not be loaded.") {
		t.Errorf("the failed room screen shows %q", got)
	}
	if visitor.isVisible("error") || !visitor.isVisible("retry-button") {
		t.Error("want only the error dismissed, with Retry still there")
	}
}
