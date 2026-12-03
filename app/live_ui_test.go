package main

import (
	"testing"

	"github.com/chromedp/chromedp"
)

const (
	emptyListMessage = "No questions yet. Ask the first one."
	stallFetches     = `(() => { window.fetch = () => new Promise(() => {}); return true })()`
	countRoomReads   = `(() => {
  window.roomReads = 0;
  const original = window.fetch;
  window.fetch = (url, options) => {
    if (String(url).includes("/api/rooms/")) window.roomReads++;
    return original(url, options);
  };
  return true;
})()`
)

func joinRoomInUI(t *testing.T, ui *uiServer, code string) *page {
	t.Helper()
	participant := ui.visitor()
	participant.open("/")
	participant.fill("room-code-input", code)
	participant.click("join-room")
	participant.waitForText("room-code", code)
	return participant
}

func TestUI_Room_AnotherVisitorAsks_QuestionAppearsWithoutReload(t *testing.T) {
	ui := startUI(t)
	host, code := createRoomInUI(t, ui)
	participant := joinRoomInUI(t, ui, code)
	participant.evaluate(setSameDocumentMark)

	host.fill("question-input", "Will the slides be shared?")
	host.click("ask-question")

	participant.waitForQuestion("Will the slides be shared?", 0)
	if !readOnPage[bool](participant, checkSameDocumentMark) {
		t.Error("the participant's page was reloaded to show the new question")
	}
}

func TestUI_Room_NoQuestions_ShowsEmptyMessageAndNoQuestion(t *testing.T) {
	ui := startUI(t)

	host, _ := createRoomInUI(t, ui)

	host.waitForText("empty-list", emptyListMessage)
	if got := host.texts("question"); len(got) != 0 {
		t.Errorf("the empty room lists %q, want no question", got)
	}
}

func TestUI_Room_FirstReadPending_ShowsLoadingAndNoEmptyMessage(t *testing.T) {
	ui := startUI(t)
	host, code := createRoomInUI(t, ui)
	host.waitForText("empty-list", emptyListMessage)
	host.evaluate(stallFetches)
	host.evaluate(`(() => { location.hash = "#/"; return true })()`)
	host.waitForText("create-room", "Create a room")

	host.evaluate(`(() => { location.hash = "#/rooms/` + code + `"; return true })()`)

	host.waitForText("question-list", "Loading questions…")
	if host.isVisible("empty-list") {
		t.Error("the empty-list message is shown before the room was read")
	}
}

func TestUI_Room_ScreenLeft_PollingStops(t *testing.T) {
	ui := startUI(t)
	host, _ := createRoomInUI(t, ui)
	host.waitForText("empty-list", emptyListMessage)
	host.evaluate(`(() => { location.hash = "#/"; return true })()`)
	runOnPage(host, "waiting for the start screen", chromedp.WaitVisible(byTestID("create-room")))
	host.evaluate(countRoomReads)

	host.evaluate(`new Promise(resolve => setTimeout(() => resolve(true), 1500))`)

	if reads := readOnPage[int](host, "window.roomReads"); reads != 0 {
		t.Errorf("the page read the room %d times in 1.5 s after leaving it, want 0", reads)
	}
}
