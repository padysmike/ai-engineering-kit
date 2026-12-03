package main

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

// recordFetches makes the page keep every request's URL and Authorization
// header and every response's body in window.recordedFetches.
const recordFetches = `(() => {
  window.recordedFetches = [];
  const original = window.fetch;
  window.fetch = async (url, options = {}) => {
    const response = await original(url, options);
    const body = await response.clone().text();
    window.recordedFetches.push({ url: String(url), authorization: (options.headers || {}).Authorization || "", body });
    return response;
  };
  return true;
})()`

type recordedFetch struct {
	URL           string `json:"url"`
	Authorization string `json:"authorization"`
	Body          string `json:"body"`
}

func createRoomInUI(t *testing.T, ui *uiServer) (*page, string) {
	t.Helper()
	host := ui.visitor()
	host.open("/")
	host.click("create-room")
	return host, host.text("room-code")
}

func readOnPage[T any](p *page, script string) T {
	return runOnPage(p, "running "+script, chromedp.Evaluate[T](script))
}

func TestUI_Start_HostCreatesRoom_RoomScreenShowsCodeAndOnePerson(t *testing.T) {
	ui := startUI(t)

	host, code := createRoomInUI(t, ui)

	if !roomCodeShape.MatchString(code) {
		t.Errorf("room code %q, want 6 characters from A-Z and 0-9", code)
	}
	host.waitForText("participant-count", "1")
	if host.isVisible("create-room") {
		t.Error("the start screen is still shown in the room")
	}
}

func TestUI_Start_ParticipantJoinsWithLowerCaseCode_BothSeeTwoPeople(t *testing.T) {
	ui := startUI(t)
	host, code := createRoomInUI(t, ui)
	participant := ui.visitor()
	participant.open("/")

	participant.fill("room-code-input", strings.ToLower(code))
	participant.click("join-room")

	participant.waitForText("room-code", code)
	participant.waitForText("participant-count", "2")
	host.waitForText("participant-count", "2")
}

func TestUI_Start_UnknownCode_ShowsRoomNotFound(t *testing.T) {
	ui := startUI(t)
	participant := ui.visitor()
	participant.open("/")

	participant.fill("room-code-input", "ZZZZZZ")
	participant.click("join-room")

	participant.waitForText("error", "Room not found")
	if !participant.isVisible("join-room") {
		t.Error("the start screen is not shown after the refusal")
	}
}

func TestUI_Room_OpenedWithoutToken_StartScreenHasCodeFilledIn(t *testing.T) {
	ui := startUI(t)
	_, code := createRoomInUI(t, ui)
	stranger := ui.visitor()

	stranger.open("/#/rooms/" + code)

	if got := readOnPage[string](stranger, `document.querySelector('[data-testid="room-code-input"]').value`); got != code {
		t.Errorf("room code input = %q, want %q", got, code)
	}
	if !stranger.isVisible("join-room") || stranger.isVisible("room-code") {
		t.Error("want the start screen, not the room screen")
	}
}

// The token is the participant's identity (ADR 0005): it must stay in this
// tab's sessionStorage and travel only in the Authorization header.
func TestUI_Room_HostToken_KeptInSessionStorageAndSentOnlyAsBearer(t *testing.T) {
	ui := startUI(t)
	host := ui.visitor()
	host.open("/")
	host.evaluate(recordFetches)

	host.click("create-room")

	code := host.text("room-code")
	host.waitForText("participant-count", "1")
	stored := readOnPage[string](host, `sessionStorage.getItem("token:`+code+`") || ""`)
	var created membershipResponse
	roomReads := 0
	for _, f := range readOnPage[[]recordedFetch](host, `window.recordedFetches`) {
		if strings.HasSuffix(f.URL, "/api/rooms") {
			if err := json.Unmarshal([]byte(f.Body), &created); err != nil {
				t.Fatalf("createRoom body %q: %v", f.Body, err)
			}
		}
		if strings.HasSuffix(f.URL, "/api/rooms/"+code) {
			roomReads++
			if f.Authorization != "Bearer "+stored {
				t.Errorf("%s sent Authorization %q, want %q", f.URL, f.Authorization, "Bearer "+stored)
			}
		}
		if stored != "" && strings.Contains(f.URL, stored) {
			t.Errorf("request URL %s contains the token", f.URL)
		}
	}
	if roomReads == 0 {
		t.Error("the room screen never called getRoom")
	}
	if stored == "" || stored != created.ParticipantToken {
		t.Errorf("sessionStorage token:%s = %q, want the returned participantToken %q", code, stored, created.ParticipantToken)
	}
	if href := readOnPage[string](host, `location.href`); strings.Contains(href, stored) {
		t.Errorf("page URL %s contains the token", href)
	}
}
