package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/chromedp/chromedp"
)

const (
	// slowRequests delays every request and counts the posts.
	slowRequests = `(() => { const real = window.fetch; window.posts = 0; window.fetch = (path, options) => { if (options.method === "POST") window.posts++; return new Promise(resolve => setTimeout(resolve, 400)).then(() => real(path, options)) }; return true })()`
	// answerPostsWith makes the server's answer to a post a refusal and counts
	// the loads of the room that follow.
	answerPostsWith = `(() => { const real = window.fetch; window.loads = 0; window.fetch = (path, options) => { if (options.method === "POST") return Promise.resolve(new Response(JSON.stringify({ message: %q }), { status: %d })); return real(path, options).then(response => { window.loads++; return response }) }; return true })()`
)

// participantInUI opens a room and joins it on one device. The room is opened
// without a tab of its own: every tab adds browser processes, and the gate
// limits how many a test run may have.
func participantInUI(t *testing.T) (*page, string) {
	t.Helper()
	ui := startUI(t)
	code := openRoomOverHTTP(t, ui)
	participant := ui.visitor()
	participant.open("/#/rooms/" + code)
	participant.waitForText("room-code", code)
	return participant, code
}

func openRoomOverHTTP(t *testing.T, ui *uiServer) string {
	t.Helper()
	response, err := http.Post(ui.url+"/api/rooms", "", nil)
	if err != nil {
		t.Fatalf("opening a room: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	var opened openedRoomResponse
	if err := json.NewDecoder(response.Body).Decode(&opened); err != nil {
		t.Fatalf("opening a room: %v", err)
	}
	return opened.Code
}

func (p *page) waitForQuestions(want ...string) {
	p.waitUntil(fmt.Sprintf("the room shows %q", want), fmt.Sprintf(
		`document.querySelectorAll('[data-testid="question-text"]').length === %d`, len(want)))
	if got := p.texts("question-text"); !slices.Equal(got, want) {
		p.ui.tester.Fatalf("questions = %q, want %q", got, want)
	}
}

func TestUI_PostForm_Enter_SendsAndShiftEnterAddsALine(t *testing.T) {
	participant, _ := participantInUI(t)
	participant.fill("question-input", "first line")

	participant.pressEnter("question-input", chromedp.ModifierShift)
	participant.keepTyping("question-input", "second line")
	participant.pressEnter("question-input")

	participant.waitForText("post-status", "Question sent")
	participant.waitForQuestions("first line\nsecond line")
	if got := participant.value("question-input"); got != "" {
		t.Errorf("the field still holds %q", got)
	}
	if participant.isVisible("empty-state") {
		t.Error("the empty state stays beside a question")
	}
}

func TestUI_PostForm_SubmitWhilePending_PostsOnce(t *testing.T) {
	participant, _ := participantInUI(t)
	participant.evaluate(slowRequests)

	participant.fill("question-input", "Only once?")
	participant.pressEnter("question-input")
	participant.pressEnter("question-input")
	participant.click("post-button")

	participant.waitForQuestions("Only once?")
	if got := participant.read(`String(window.posts)`); got != "1" {
		t.Errorf("posts = %s, want 1", got)
	}
}

func TestUI_PostForm_TextTypedWhilePending_SurvivesTheSuccess(t *testing.T) {
	participant, _ := participantInUI(t)
	participant.evaluate(slowRequests)
	participant.fill("question-input", "First?")
	participant.pressEnter("question-input")

	participant.paste("question-input", "Next one")

	participant.waitForText("post-status", "Question sent")
	if got := participant.value("question-input"); got != "Next one" {
		t.Errorf("the field holds %q", got)
	}
}

func TestUI_PostForm_Counter_CountsTrimmedCodePoints(t *testing.T) {
	tests := []struct{ name, text, want string }{
		{"WHEN space surrounds the text THEN it is not counted", "  ab  ", "2 / 280"},
		{"WHEN emoji take two UTF-16 units THEN each counts once", "😀😀", "2 / 280"},
		{"WHEN the text has 280 characters THEN there is no warning", strings.Repeat("a", 280), "280 / 280"},
		{"WHEN the text has 281 characters THEN it says too long", strings.Repeat("a", 281), "281 / 280 (too long)"},
	}
	// One browser serves every case: the cases only replace the text.
	participant, _ := participantInUI(t)
	for _, tc := range tests {
		t.Log(tc.name)

		participant.paste("question-input", tc.text)

		participant.waitForText("question-counter", tc.want)
	}
}

func TestUI_PostForm_Refusal_ShowsTheMessageAndKeepsTheDraft(t *testing.T) {
	participant, _ := participantInUI(t)
	draft := strings.Repeat("a", 281)
	participant.paste("question-input", draft)

	participant.click("post-button")

	participant.waitForText("error", "A question can have at most 280 characters")
	participant.waitUntil("the button is usable", `!document.querySelector('[data-testid="post-button"]').disabled`)
	if participant.value("question-input") != draft || len(participant.texts("question")) != 0 {
		t.Error("want the draft kept and no question in the room")
	}
}

func TestUI_PostForm_SuccessAfterARefusal_ClearsTheError(t *testing.T) {
	participant, _ := participantInUI(t)
	participant.click("post-button")
	participant.waitForText("error", "A question cannot be empty")

	participant.fill("question-input", "Better?")
	participant.pressEnter("question-input")

	participant.waitForQuestions("Better?")
	if participant.isVisible("error") {
		t.Errorf("error still shown: %q", participant.text("error"))
	}
}

func TestUI_PostForm_RefusalBecauseOfTheRoom_ReloadsAndKeepsTheMessage(t *testing.T) {
	participant, _ := participantInUI(t)
	participant.evaluate(fmt.Sprintf(answerPostsWith, "The room is closed", 409))

	participant.fill("question-input", "Too late?")
	participant.pressEnter("question-input")

	participant.waitUntil("the room is loaded again", `window.loads === 1`)
	participant.waitForText("error", "The room is closed")
	if got := participant.value("question-input"); got != "Too late?" {
		t.Errorf("the field holds %q", got)
	}
}

func TestUI_PostForm_QuestionWithMarkup_IsShownAsText(t *testing.T) {
	participant, _ := participantInUI(t)
	markup := `<img src=x onerror=alert(1)>`

	participant.fill("question-input", markup)
	participant.pressEnter("question-input")

	participant.waitForQuestions(markup)
	if got := participant.read(`String(document.querySelectorAll("img").length)`); got != "0" {
		t.Errorf("the question made %s image elements", got)
	}
}

func TestUI_Room_Presenter_HasNoQuestionForm(t *testing.T) {
	presenter, _ := openRoomInUI(startUI(t))

	presenter.text("presenter-notice")

	if presenter.isVisible("question-input") || presenter.isVisible("post-button") {
		t.Error("the presenter sees the question form")
	}
}

func TestUI_PostForm_NetworkFailure_SaysItMayNotBeSentAndReloads(t *testing.T) {
	participant, _ := participantInUI(t)
	participant.evaluate(fmt.Sprintf(failRequestsTo, 1, "/api/rooms/"))

	participant.fill("question-input", "Did you get this?")
	participant.pressEnter("question-input")

	participant.waitForText("post-status", "Your question may not have been sent. Check the list before you send it again.")
	participant.waitForText("error", "Could not reach the server")
	participant.waitUntil("the button is usable", `!document.querySelector('[data-testid="post-button"]').disabled`)
	if participant.value("question-input") != "Did you get this?" || participant.isVisible("reload-room-button") {
		t.Error("want the draft kept and no Reload room button")
	}
}

func TestUI_PostForm_ReloadFailsToo_ReloadRoomUnblocksTheForm(t *testing.T) {
	participant, code := participantInUI(t)
	withoutLiveUpdates(participant, code)
	participant.evaluate(fmt.Sprintf(failRequestsTo, 2, "/api/rooms/"))
	participant.fill("question-input", "Anyone there?")
	participant.pressEnter("question-input")
	participant.text("reload-room-button")
	participant.click("error-dismiss")
	blocked := participant.read(`String(document.querySelector('[data-testid="post-button"]').disabled)`)
	if blocked != "true" || !participant.isVisible("reload-room-button") {
		t.Fatalf("after Dismiss: button disabled = %s, want true, with Reload room still shown", blocked)
	}

	participant.click("reload-room-button")

	participant.waitUntil("the button is usable", `!document.querySelector('[data-testid="post-button"]').disabled`)
	if participant.isVisible("reload-room-button") || participant.isVisible("error") {
		t.Error("Reload room or the error stays after a successful reload")
	}
	if got := participant.value("question-input"); got != "Anyone there?" {
		t.Errorf("the draft is %q", got)
	}
}

func TestUI_PostForm_LeavingTheRoom_DropsTheDraft(t *testing.T) {
	participant, code := participantInUI(t)
	participant.fill("question-input", "half a thought")
	participant.open("/#/")
	participant.text("code-input")

	participant.open("/#/rooms/" + code)

	participant.waitForText("room-code", code)
	if got := participant.value("question-input"); got != "" {
		t.Errorf("the field holds %q", got)
	}
}
