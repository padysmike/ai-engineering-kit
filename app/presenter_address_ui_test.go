package main

import (
	"fmt"
	"strings"
	"testing"
)

const cannotPresent = "This browser can't present this room. Presenter controls work only in the browser that opened it."

// presenterParts counts what only the presenter view shows.
const presenterParts = `String(["presenter-notice", "participant-view-link", "qr-panel", "qr-toggle", "close-button", "answer-button"].filter(id => [...document.querySelectorAll('[data-testid="' + id + '"]')].some(e => e.checkVisibility())).length + document.querySelectorAll('[data-testid="qr-code"]').length)`

func (p *page) expectAddress(t *testing.T, path string) {
	t.Helper()
	if got, want := p.location(), p.ui.url+path; got != want {
		t.Errorf("address = %s, want %s", got, want)
	}
}

func (p *page) expectParticipantView(t *testing.T) {
	t.Helper()
	p.text("question-input")
	if got := p.read(presenterParts); got != "0" {
		t.Errorf("the participant view has %s presenter parts", got)
	}
}

func (p *page) link(testID, property string) string {
	return p.read(fmt.Sprintf(`String(document.querySelector('[data-testid="%s"]').%s)`, testID, property))
}

// openAnew loads an address in a fresh document with the same storage, as a new
// tab of the same browser does.
func (p *page) openAnew(path string) {
	p.open("/")
	p.waitForText("service-status", "ok")
	p.open(path)
	p.reload()
}

func TestUI_PresenterAddress_OpenRoomGoesThere_AndAReloadStays(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	path := "/#/rooms/" + code + "/present"
	presenter.expectAddress(t, path)

	presenter.reload()

	presenter.text("presenter-notice")
	presenter.expectAddress(t, path)

	// A lowercase code is put right and the suffix stays.
	presenter.openAnew("/#/rooms/" + strings.ToLower(code) + "/present")
	presenter.text("presenter-notice")
	presenter.expectAddress(t, path)
}

func TestUI_PresenterAddress_JoinWithTheOwnKey_ShowsTheParticipantView(t *testing.T) {
	tests := []struct {
		name string
		join func(presenter *page, code string)
	}{
		{"WHEN the code is typed THEN the participant view is shown", func(presenter *page, code string) {
			presenter.open("/")
			presenter.fill("code-input", code+"\r")
		}},
		{"WHEN the room's address is followed THEN the participant view is shown", func(presenter *page, code string) {
			presenter.openAnew("/#/rooms/" + code)
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			presenter, code := openRoomInUI(startUI(t))
			postOverHTTP(t, presenter.ui, code, "Why Go?")

			tc.join(presenter, code)

			presenter.text("presenter-view-link")
			presenter.questionID("Why Go?")
			presenter.expectParticipantView(t)
			presenter.expectAddress(t, "/#/rooms/"+code)
			if presenter.stored("presenterKey:"+code) == "" || presenter.isVisible("presenter-lost") {
				t.Error("want the key kept and no explanation")
			}
		})
	}
}

func TestUI_PresenterAddress_ViewLinks_SwitchBothWays(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	postOverHTTP(t, presenter.ui, code, "Why Go?")
	presenter.questionID("Why Go?")
	presenter.resize(1280, 900)
	if got := presenter.link("participant-view-link", "textContent"); got != "Open participant view (opens in a new tab)" {
		t.Errorf("link text = %q", got)
	}
	href := presenter.link("participant-view-link", `getAttribute("href")`)
	if href != "#/rooms/"+code || presenter.link("participant-view-link", "target") != "_blank" || presenter.link("participant-view-link", "rel") != "noopener" {
		t.Errorf("the link opens %q", href)
	}
	if presenter.isVisible("presenter-view-link") {
		t.Error("the presenter view links to itself")
	}

	// The same address in a fresh document, as the new tab gets it.
	presenter.openAnew("/" + href)

	presenter.text("presenter-view-link")
	presenter.expectParticipantView(t)

	presenter.click("presenter-view-link")

	presenter.text("presenter-notice")
	presenter.waitUntil("the QR image has loaded", qrCodeLoaded)
	presenter.expectAddress(t, "/#/rooms/"+code+"/present")

	// Back in the same page, nothing of the presenter view or its width is left.
	presenter.open("/#/rooms/" + code)

	presenter.text("presenter-view-link")
	presenter.expectParticipantView(t)
	if got := presenter.read(`getComputedStyle(document.querySelector("main")).maxWidth`); got != "640px" {
		t.Errorf("the participant view is %s wide at most", got)
	}
}

func TestUI_PresenterAddress_WithoutTheKey_ExplainsOnceAndGoesToTheRoomsAddress(t *testing.T) {
	ui := startUI(t)
	code := openRoomOverHTTP(t, ui)
	visitor := ui.visitor()

	visitor.open("/#/rooms/" + strings.ToLower(code) + "/present")

	if got := visitor.text("presenter-lost"); got != cannotPresent {
		t.Errorf("the notice says %q", got)
	}
	visitor.expectParticipantView(t)
	visitor.expectAddress(t, "/#/rooms/"+code)
	if visitor.isVisible("presenter-view-link") || visitor.focusedTestID() == "presenter-lost" {
		t.Error("want no link to presenting and the focus left alone")
	}

	visitor.reload()

	visitor.expectParticipantView(t)
	if visitor.isVisible("presenter-lost") || visitor.isVisible("presenter-view-link") {
		t.Error("want a plain participant view after a reload")
	}
}

func TestUI_PresenterAddress_KeyRefused_GoesToTheRoomsAddress(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	presenter.evaluate(fmt.Sprintf(answerCloseWith, 403))

	presenter.confirmClosing()

	presenter.waitForFocus("presenter-lost")
	presenter.waitForText("presenter-lost", cannotPresent)
	presenter.expectParticipantView(t)
	presenter.expectAddress(t, "/#/rooms/"+code)
	if presenter.isVisible("presenter-view-link") {
		t.Error("a browser without the key links to presenting")
	}

	presenter.reload()

	presenter.expectParticipantView(t)
	if presenter.isVisible("presenter-lost") {
		t.Error("the explanation is back after a reload")
	}
}

func TestUI_PresenterAddress_AnythingElseAfterTheCode_IsNotFoundAndKeepsTheKey(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	for _, suffix := range []string{"/present/x", "/other", "/presenter"} {
		presenter.openAnew("/#/rooms/" + code + suffix)

		presenter.text("room-not-found")
		if presenter.isVisible("presenter-notice") || presenter.stored("presenterKey:"+code) == "" {
			t.Errorf("%s: want Not found with the key kept", suffix)
		}
	}
}

func TestUI_PresenterAddress_UnknownRoom_DropsTheStoredKey(t *testing.T) {
	visitor := startUI(t).visitor()
	visitor.open("/")
	visitor.waitForText("service-status", "ok")
	visitor.evaluate(`(() => { localStorage.setItem("presenterKey:NOROOM", "stale"); return true })()`)

	visitor.open("/#/rooms/noroom/present")

	visitor.text("room-not-found")
	if got := visitor.stored("presenterKey:NOROOM"); got != "" {
		t.Errorf("the key of the unknown room is %q", got)
	}
}

func TestUI_PresenterAddress_ViewLinksOnAPhone_AreLargeEnoughAlsoInAClosedRoom(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	presenter.resize(360, 640)
	large := func(testID string) {
		t.Helper()
		presenter.text(testID)
		tall := presenter.read(fmt.Sprintf(`String(document.querySelector('[data-testid="%s"]').getBoundingClientRect().height >= 44)`, testID))
		if tall != "true" || presenter.read(scrollsSideways) != "false" {
			t.Errorf("%s: 44 px high = %s, sideways = %s", testID, tall, presenter.read(scrollsSideways))
		}
	}
	large("participant-view-link")
	presenter.confirmClosing()
	presenter.text("closed-notice")

	presenter.openAnew("/#/rooms/" + code)

	presenter.text("closed-notice")
	large("presenter-view-link")
}
