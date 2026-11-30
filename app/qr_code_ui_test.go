package main

import (
	"fmt"
	"strings"
	"testing"
)

const (
	// answerJoinURL gives the page's loads of a room another joinUrl, as a server
	// at another address would.
	answerJoinURL = `(() => { const real = window.fetch; window.fetch = (path, options) => options.method === "GET" && path.startsWith("/api/rooms/") ? real(path, options).then(async r => new Response(JSON.stringify({ ...await r.json(), joinUrl: %q }), { status: r.status })) : real(path, options); return true })()`
	// countImageLoads counts how often the page sets the QR image's address.
	countImageLoads = `(() => { window.imageLoads = 0; new MutationObserver(changes => window.imageLoads += changes.length).observe(document.querySelector('[data-testid="qr-code"]'), { attributes: true, attributeFilter: ["src"] }); return true })()`
	scrollsSideways = `String(document.documentElement.scrollWidth > document.documentElement.clientWidth)`
)

func TestUI_QRCode_Presenter_SeesAScannableCodeAndCanHideIt(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	decoded, err := presenter.scanQRCode()
	if err != nil || decoded != presenter.ui.url+"/#/rooms/"+code {
		t.Fatalf("scanned %q: %v", decoded, err)
	}

	presenter.click("qr-toggle")

	presenter.waitForText("qr-toggle", "Show QR code")
	if presenter.isVisible("qr-code") || presenter.read(`document.querySelector('[data-testid="qr-toggle"]').ariaExpanded`) != "false" {
		t.Error("the panel is still shown")
	}
	presenter.click("qr-toggle")
	presenter.waitForText("qr-toggle", "Hide QR code")
	presenter.text("qr-room-code")
}

func TestUI_QRCode_Participant_HasNoPanel(t *testing.T) {
	participant, _ := participantInUI(t)

	participant.text("question-input")

	if participant.isVisible("qr-panel") || participant.isVisible("qr-toggle") {
		t.Error("a participant sees the QR panel")
	}
	if got := participant.read(`String(document.querySelectorAll('[data-testid="qr-code"]').length)`); got != "0" {
		t.Errorf("a participant's page has %s QR images", got)
	}
}

func TestUI_QRCode_RoomShownAgain_KeepsTheImageAndTheChoiceToHideIt(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	postOverHTTP(t, presenter.ui, code, "Why Go?")
	presenter.reload()
	presenter.waitUntil("the QR image has loaded", qrCodeLoaded)
	presenter.evaluate(countImageLoads)
	presenter.click("qr-toggle")

	presenter.clickVote("Why Go?")

	presenter.expectVote(t, "Why Go?", true, "Upvote, 1 vote")
	if presenter.isVisible("qr-panel") || presenter.read(`String(window.imageLoads)`) != "0" {
		t.Error("showing the room again opened the panel or loaded the image anew")
	}
}

func TestUI_QRCode_ImageFails_SaysSoAndKeepsTheRoomCode(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	presenter.waitUntil("the QR image has loaded", qrCodeLoaded)

	presenter.evaluate(`(() => { document.querySelector('[data-testid="qr-code"]').dispatchEvent(new Event("error")); return true })()`)

	presenter.waitForText("qr-error", "The QR code could not be loaded.")
	if presenter.isVisible("qr-code") || presenter.text("qr-room-code") != code {
		t.Error("want the broken image gone and the room code shown")
	}
}

func TestUI_QRCode_WarningDependsOnTheJoinURLsHost(t *testing.T) {
	tests := []struct {
		name, joinURL string
		warns         bool
	}{
		{"WHEN the address is localhost THEN the page warns", "http://localhost:8080/#/rooms/X", true},
		{"WHEN the address is the IPv4 loopback THEN the page warns", "http://127.0.0.1:8080/#/rooms/X", true},
		{"WHEN the address is the IPv6 loopback THEN the page warns", "http://[::1]:8080/#/rooms/X", true},
		{"WHEN the address is on the network THEN there is no warning", "http://192.168.1.20:8080/#/rooms/X", false},
		{"WHEN the address is a public name THEN there is no warning", "https://localhost.example.com/#/rooms/X", false},
	}
	// One browser serves every case: each one shows the room again.
	presenter, code := openRoomInUI(startUI(t))
	for _, tc := range tests {
		t.Log(tc.name)
		presenter.open("/")
		presenter.waitForText("service-status", "ok")
		presenter.evaluate(fmt.Sprintf(answerJoinURL, tc.joinURL))

		presenter.open("/#/rooms/" + code)

		presenter.waitForText("room-code", code)
		if got := presenter.isVisible("local-address-warning"); got != tc.warns {
			t.Errorf("%s: warning shown = %t", tc.name, got)
		}
	}
}

func TestUI_QRCode_DarkColours_StaysDarkOnWhiteAndScannable(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))

	presenter.useDarkColours()

	decoded, err := presenter.scanQRCode()
	if err != nil || !strings.HasSuffix(decoded, "/#/rooms/"+code) {
		t.Errorf("scanned %q: %v", decoded, err)
	}
	if got := presenter.read(`getComputedStyle(document.querySelector('[data-testid="qr-code"]')).backgroundColor`); got != "rgb(255, 255, 255)" {
		t.Errorf("the margin is %s, want white", got)
	}
}

func TestUI_QRCode_Layouts(t *testing.T) {
	tests := []struct {
		name          string
		width         int64
		beside        bool
		wantImageSide string
	}{
		{"WHEN the screen is a narrow phone THEN the panel is above the list", 360, false, "256"},
		{"WHEN the screen is wide THEN the panel is beside the list", 1100, true, "256"},
		{"WHEN the screen is a large one THEN the code is shown at full size", 1920, true, "512"},
	}
	// One browser serves every width.
	presenter, code := openRoomInUI(startUI(t))
	postOverHTTP(t, presenter.ui, code, strings.Repeat("averylongword", 12))
	presenter.reload()
	presenter.waitForText("room-code", code)
	for _, tc := range tests {
		t.Log(tc.name)

		presenter.resize(tc.width, 900)

		decoded, err := presenter.scanQRCode()
		if err != nil || !strings.HasSuffix(decoded, "/#/rooms/"+code) {
			t.Errorf("%s: scanned %q: %v", tc.name, decoded, err)
		}
		beside := presenter.read(`(() => { const box = id => document.querySelector('[data-testid="' + id + '"]').getBoundingClientRect(); return String(box("qr-panel").left >= box("question-list").right) })()`)
		// The content width is the image without its white padding.
		side := presenter.read(`getComputedStyle(document.querySelector('[data-testid="qr-code"]')).width.replace("px", "")`)
		if beside != fmt.Sprint(tc.beside) || side != tc.wantImageSide || presenter.read(scrollsSideways) != "false" {
			t.Errorf("%s: beside = %s, image width = %s, sideways = %s", tc.name, beside, side, presenter.read(scrollsSideways))
		}
	}
}
