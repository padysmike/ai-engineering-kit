package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	// recordSockets keeps every socket the page opens and notes which of them
	// has received a message.
	recordSockets = `(() => { const Real = window.WebSocket; window.sockets = []; window.WebSocket = class extends Real { constructor(...args) { super(...args); window.sockets.push(this); this.addEventListener("message", () => { this.received = true }) } }; return true })()`
	// endSocket ends the connection as a lost network does, from the page's view.
	endSocket = `(() => { window.sockets.at(-1).close(); return true })()`
	// muteSocket keeps the connection open but no longer hands on its messages.
	muteSocket   = `(() => { window.sockets.at(-1).onmessage = null; return true })()`
	becomeHidden = `(() => { document.dispatchEvent(new Event("visibilitychange")); return true })()`
	// roomGone answers every load of the room as for a room that was deleted.
	roomGone = `(() => { const real = window.fetch; window.fetch = (path, options) => options.method === "GET" ? Promise.resolve(new Response(JSON.stringify({ message: "This room does not exist" }), { status: 404 })) : real(path, options); return true })()`
	// staleLoad loses every post, and hands over the next load of the room 1.5 s
	// after the server has answered it.
	staleLoad = `(() => { const real = window.fetch; window.asked = false; window.answered = false; window.fetch = (path, options) => { if (options.method === "POST") return Promise.reject(new TypeError("offline")); window.asked = true; return real(path, options).then(response => new Promise(resolve => setTimeout(() => { window.answered = true; resolve(response) }, 1500))) }; return true })()`
)

// connected waits until the page's socket number n is its latest and has sent
// the room.
func (p *page) connected(n int) {
	p.waitUntil(fmt.Sprintf("socket %d has sent the room", n),
		fmt.Sprintf(`window.sockets.length === %d && window.sockets.at(-1).received === true`, n))
}

// liveParticipantInUI joins a new room with the questions on one device, whose
// sockets the test can reach.
func liveParticipantInUI(t *testing.T, questions ...string) (*uiServer, *page, string) {
	t.Helper()
	ui := startUI(t)
	code := openRoomOverHTTP(t, ui)
	for _, text := range questions {
		postOverHTTP(t, ui, code, text)
	}
	participant := ui.visitor()
	participant.open("/")
	participant.waitForText("service-status", "ok")
	participant.evaluate(recordSockets)
	participant.open("/#/rooms/" + code)
	participant.connected(1)
	return ui, participant, code
}

func (p *page) disabled(selector string) bool {
	return p.read(fmt.Sprintf(`String(document.querySelector(%q).disabled)`, selector)) == "true"
}

func TestUI_Live_SocketEnds_SaysReconnectingAndConnectsAgain(t *testing.T) {
	ui, participant, code := liveParticipantInUI(t)

	participant.evaluate(endSocket)

	participant.waitForText("connection-status", "Reconnecting…")
	postOverHTTP(t, ui, code, "While away?")
	participant.connected(2)
	participant.waitForQuestions("While away?")
	if participant.isVisible("connection-status") {
		t.Error("the status stays after the first message")
	}
}

func TestUI_Live_RoomGoneOnReconnect_ShowsNotFoundAndStops(t *testing.T) {
	_, participant, _ := liveParticipantInUI(t)
	participant.evaluate(roomGone)

	participant.evaluate(endSocket)

	participant.text("room-not-found")
	time.Sleep(1500 * time.Millisecond)
	if got := participant.number(`window.sockets.length`); got != 1 {
		t.Errorf("sockets = %d, want no new one", got)
	}
}

func TestUI_Live_PageVisibleAgain_ReplacesTheSocket(t *testing.T) {
	ui, participant, code := liveParticipantInUI(t)
	participant.evaluate(muteSocket)

	participant.evaluate(becomeHidden)

	participant.connected(2)
	postOverHTTP(t, ui, code, "Awake?")
	participant.waitForQuestions("Awake?")
	if got := participant.number(`window.sockets[0].readyState`); got < 2 {
		t.Errorf("the old socket has state %d, want it closing or closed", got)
	}
}

func TestUI_Live_LeavingTheRoom_ClosesTheSocketForGood(t *testing.T) {
	_, participant, _ := liveParticipantInUI(t)

	participant.open("/#/")

	participant.waitUntil("the socket is closed", `window.sockets[0].readyState >= 2`)
	time.Sleep(1500 * time.Millisecond)
	if got := participant.number(`window.sockets.length`); got != 1 {
		t.Errorf("sockets = %d, want no new one", got)
	}
}

func TestUI_Live_OlderLoad_DoesNotReplaceANewerMessageButEndsTheWait(t *testing.T) {
	ui, participant, code := liveParticipantInUI(t)
	participant.evaluate(staleLoad)
	participant.fill("question-input", "Lost?")
	participant.click("post-button")
	participant.waitUntil("the room is being loaded", `window.asked`)
	time.Sleep(300 * time.Millisecond) // the server has answered the load by now
	postOverHTTP(t, ui, code, "Newer?")
	participant.waitForQuestions("Newer?")

	participant.waitUntil("the older answer has arrived and the button is usable",
		`window.answered && !document.querySelector('[data-testid="post-button"]').disabled`)

	if got := participant.texts("question-text"); !slices.Equal(got, []string{"Newer?"}) {
		t.Errorf("questions = %q, want the newer room to stay", got)
	}
}

func TestUI_Live_SocketBringsNoResult_LoadsTheRoomAfterTwoSeconds(t *testing.T) {
	_, voter, _ := liveParticipantInUI(t, "Why Go?")
	voter.evaluate(muteSocket)
	started := time.Now()

	voter.clickVote("Why Go?")

	time.Sleep(time.Second)
	if !voter.disabled(voter.onQuestion("Why Go?", "vote-button")) || voter.votePressed("Why Go?") {
		t.Error("after 1 s: want the button disabled, showing the old state")
	}
	voter.expectVote(t, "Why Go?", true, "Upvote, 1 vote")
	if took := time.Since(started); took < 2*time.Second {
		t.Errorf("the room was loaded after %s, want 2 s", took)
	}
}

func TestUI_Live_UpdateWhileTyping_KeepsTheDraftFocusAndScroll(t *testing.T) {
	questions := make([]string, 30)
	for i := range questions {
		questions[i] = fmt.Sprintf("Question %d?", i+1)
	}
	ui, participant, code := liveParticipantInUI(t, questions...)
	participant.fill("question-input", "half a thought")
	participant.evaluate(`(() => { window.scrollTo(0, 400); return true })()`)
	before := participant.number(`Math.round(window.scrollY)`)

	postOverHTTP(t, ui, code, "One more?")

	participant.waitUntil("the new question is shown",
		`document.querySelectorAll('[data-testid="question"]').length === 31`)
	if got := participant.number(`Math.round(window.scrollY)`); got != before || before == 0 {
		t.Errorf("scroll = %d, was %d", got, before)
	}
	if participant.value("question-input") != "half a thought" || participant.focusedTestID() != "question-input" {
		t.Errorf("draft = %q, focus on %q", participant.value("question-input"), participant.focusedTestID())
	}
}

func TestUI_Live_UpdateDuringAConfirmation_LeavesItOpenAndFocused(t *testing.T) {
	ui := startUI(t)
	presenter, code := openRoomInUI(ui)
	presenter.click("close-button")
	presenter.waitForFocus("close-cancel-button")

	postOverHTTP(t, ui, code, "Before you close?")

	presenter.waitForQuestions("Before you close?")
	if !presenter.isVisible("close-confirm") || presenter.focusedTestID() != "close-cancel-button" {
		t.Errorf("confirmation shown = %t, focus on %q", presenter.isVisible("close-confirm"), presenter.focusedTestID())
	}
}

func TestUI_Live_RoomClosedWhileTyping_KeepsTheDraftAsUnsent(t *testing.T) {
	ui := startUI(t)
	presenter, code := openRoomInUI(ui)
	participant := ui.visitor()
	participant.open("/#/rooms/" + code)
	participant.waitForText("room-code", code)
	participant.fill("question-input", "Almost there")

	presenter.confirmClosing()

	participant.waitForText("unsent-draft", "Almost there")
	participant.waitForFocus("closed-notice")
	if participant.isVisible("question-input") || strings.TrimSpace(participant.text("form-closed")) == "" {
		t.Error("want the form replaced")
	}
}

// countStatusWrites counts every write to post-status, also of the same text.
const countStatusWrites = `(() => { window.statusWrites = 0; new MutationObserver(changes => { window.statusWrites += changes.length }).observe(document.querySelector('[data-testid="post-status"]'), { childList: true, characterData: true, subtree: true }); return true })()`

func TestUI_Live_UpdatesAfterAnUnknownPost_DoNotWriteTheStatusAgain(t *testing.T) {
	ui, participant, code := liveParticipantInUI(t)
	participant.evaluate(losePosts)
	participant.fill("question-input", "Did you get this?")
	participant.click("post-button")
	participant.waitUntil("the button is usable", `!document.querySelector('[data-testid="post-button"]').disabled`)
	participant.evaluate(countStatusWrites)

	postOverHTTP(t, ui, code, "Someone else's?")

	participant.waitForQuestions("Someone else's?")
	if got := participant.number(`window.statusWrites`); got != 0 {
		t.Errorf("post-status was written %d times by an update that changed nothing in it", got)
	}
}

func TestUI_Live_RoomGoneAfterAFailedReload_HidesReloadRoomAndEndsTheWait(t *testing.T) {
	_, participant, _ := liveParticipantInUI(t)
	participant.evaluate(fmt.Sprintf(failRequestsTo, 2, "/api/rooms/"))
	participant.fill("question-input", "Anyone there?")
	participant.click("post-button")
	participant.text("reload-room-button")
	participant.evaluate(roomGone)

	participant.evaluate(endSocket)

	participant.text("room-not-found")
	participant.waitUntil("the post is no longer waiting", `!document.querySelector('[data-testid="post-button"]').disabled`)
	if participant.isVisible("reload-room-button") {
		t.Error("Reload room stays beside Not found")
	}
}

// livePresenterInUI opens a room whose presenter's sockets the test can reach.
func livePresenterInUI(t *testing.T) (*page, string) {
	t.Helper()
	presenter, code := openRoomInUI(startUI(t))
	path := presenter.roomPath(code)
	presenter.open("/")
	presenter.waitForText("service-status", "ok")
	presenter.evaluate(recordSockets)
	presenter.open(path)
	presenter.connected(1)
	return presenter, code
}

func TestUI_Live_UpdatesWithTheQRCodeHidden_LeaveItHiddenAndThePageInPlace(t *testing.T) {
	presenter, code := livePresenterInUI(t)
	for i := range 20 {
		postOverHTTP(t, presenter.ui, code, fmt.Sprintf("Question %d?", i+1))
	}
	presenter.waitUntil("the questions are shown", `document.querySelectorAll('[data-testid="question"]').length === 20`)
	presenter.waitUntil("the QR image has loaded", qrCodeLoaded)
	presenter.evaluate(countImageLoads)
	presenter.click("qr-toggle")
	presenter.evaluate(`(() => { window.scrollTo(0, 300); return true })()`)
	before := presenter.number(`Math.round(window.scrollY)`)

	postOverHTTP(t, presenter.ui, code, "One more?")

	presenter.waitUntil("the new question is shown", `document.querySelectorAll('[data-testid="question"]').length === 21`)
	if presenter.isVisible("qr-panel") || presenter.number(`window.imageLoads`) != 0 {
		t.Error("the update opened the panel or loaded the image again")
	}
	if got := presenter.number(`Math.round(window.scrollY)`); before == 0 || got != before {
		t.Errorf("scroll = %d, was %d", got, before)
	}
	if got := presenter.focusedTestID(); got != "qr-toggle" {
		t.Errorf("focus is on %q, want qr-toggle", got)
	}
}

// statusCovers names which of the given elements the connection status lies over.
const statusCovers = `(ids => {
	const find = id => document.querySelector('[data-testid="' + id + '"]');
	const status = find("connection-status").getBoundingClientRect();
	return ids.filter(id => {
		const box = find(id).getBoundingClientRect();
		return box.width > 0 && box.left < status.right && box.right > status.left && box.top < status.bottom && box.bottom > status.top;
	}).join() })(%s)`

// headerKeepsItsHeight is "true" when the header is as tall without the status.
const headerKeepsItsHeight = `(() => {
	const header = document.querySelector(".room-header"), status = document.querySelector('[data-testid="connection-status"]');
	const shown = header.getBoundingClientRect().height;
	status.hidden = true;
	const hidden = header.getBoundingClientRect().height;
	status.hidden = false;
	return String(shown === hidden) })()`

func TestUI_Live_Reconnecting_MovesAndCoversNothingAtAnySize(t *testing.T) {
	presenter, code := livePresenterInUI(t)
	for i := range 20 {
		postOverHTTP(t, presenter.ui, code, fmt.Sprintf("Question %d?", i+1))
	}
	presenter.waitUntil("the questions are shown", `document.querySelectorAll('[data-testid="question"]').length === 20`)
	// The reload after the lost connection gives an address that phones can
	// use, so no warning stands above the QR code, and the next socket never
	// connects, so the status stays.
	presenter.evaluate(fmt.Sprintf(answerJoinURL, networkJoin))
	presenter.evaluate(webSocketThatNeverConnects)
	presenter.evaluate(endSocket)
	presenter.waitForText("connection-status", "Reconnecting…")
	presenter.waitUntil("the warning is gone", `document.querySelector('[data-testid="local-address-warning"]').hidden`)
	presenter.waitUntil("the QR image has loaded", qrCodeLoaded)
	tests := []struct {
		name          string
		width, height int64
		beside        bool
	}{
		{"WHEN the screen is a narrow phone", 360, 640, false},
		{"WHEN the screen is wide", 1100, 900, true},
		{"WHEN the screen is wide and just tall enough for the full code", 1280, 720, true},
	}
	for _, tc := range tests {
		t.Log(tc.name)
		presenter.resize(tc.width, tc.height)
		if presenter.read(headerKeepsItsHeight) != "true" {
			t.Errorf("%s: the status changes the height of the header", tc.name)
		}
		// On a phone the QR code scrolls under the header, which hides it anyway.
		mustStayClear := `["room-code", "qr-toggle"]`
		if tc.beside {
			mustStayClear = `["room-code", "qr-toggle", "qr-code"]`
		}
		for _, position := range []string{"0", "300"} {
			presenter.evaluate(`(() => { window.scrollTo(0, ` + position + `); return true })()`)
			if covered := presenter.read(fmt.Sprintf(statusCovers, mustStayClear)); covered != "" {
				t.Errorf("%s, scrolled to %s: the status covers %s", tc.name, position, covered)
			}
		}
		if presenter.read(scrollsSideways) != "false" {
			t.Errorf("%s: the page scrolls sideways", tc.name)
		}
		if tc.beside {
			expectCodeStaysInView(t, presenter, tc.name)
		}
	}
}
