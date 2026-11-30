package main

import (
	"fmt"
	"net/http"
	"testing"
)

const (
	// answerMarkWith answers the page's request to mark itself.
	answerMarkWith = `(() => { const real = window.fetch; window.fetch = (path, options) => path.endsWith("/answered") ? Promise.resolve(new Response(JSON.stringify({ message: %q }), { status: %d })) : real(path, options); return true })()`
	// loseMarkRequest fails marking like a lost network before the server gets it.
	loseMarkRequest = `(() => { const real = window.fetch; window.fetch = (path, options) => path.endsWith("/answered") ? Promise.reject(new TypeError("offline")) : real(path, options); return true })()`
	// loseMarkAnswer lets the server mark the question and then loses its answer.
	loseMarkAnswer = `(() => { const real = window.fetch; window.fetch = (path, options) => path.endsWith("/answered") ? real(path, options).then(() => { throw new TypeError("offline") }) : real(path, options); return true })()`
	// holdMarkRequest keeps marking pending until the test releases it.
	holdMarkRequest = `(() => { const real = window.fetch; window.fetch = (path, options) => path.endsWith("/answered") ? new Promise(resolve => window.release = () => resolve(real(path, options))) : real(path, options); return true })()`
	releaseRequest  = `(() => { window.release(); return true })()`
	// contrastOfText is the contrast between an element's text and the page.
	contrastOfText = `(() => { const page = document.body.appendChild(document.createElement("div")); page.style.background = "Canvas"; const light = colour => colour.match(/[\d.]+/g).slice(0, 3).map(v => v / 255).map(v => v <= 0.04045 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4).reduce((sum, v, i) => sum + v * [0.2126, 0.7152, 0.0722][i], 0); const [a, b] = [light(getComputedStyle(document.querySelector(%q)).color), light(getComputedStyle(page).backgroundColor)].sort((x, y) => y - x); page.remove(); return String((a + 0.05) / (b + 0.05) >= 4.5) })()`
)

// presenterWithQuestions opens a room with the questions and shows it to its
// presenter on a page without live updates.
func presenterWithQuestions(t *testing.T, texts ...string) (*page, openedRoomResponse) {
	t.Helper()
	presenter, code := openRoomInUI(startUI(t))
	for _, text := range texts {
		postOverHTTP(t, presenter.ui, code, text)
	}
	withoutLiveUpdates(presenter, code)
	presenter.questionID(texts[len(texts)-1])
	return presenter, openedRoomResponse{Code: code, PresenterKey: presenter.stored("presenterKey:" + code)}
}

// markOverHTTP marks a question behind the page's back.
func markOverHTTP(t *testing.T, ui *uiServer, opened openedRoomResponse, questionID string) {
	t.Helper()
	path := ui.url + "/api/rooms/" + opened.Code + "/questions/" + questionID + "/answered"
	request, err := http.NewRequest(http.MethodPut, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+opened.PresenterKey)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("marking the question: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("marking the question answered %d", response.StatusCode)
	}
}

// pressInScript presses a button of a question without moving the focus to it.
func (p *page) pressInScript(text, testID string) {
	p.evaluate(fmt.Sprintf(`(() => { document.querySelector(%q).click(); return true })()`, p.onQuestion(text, testID)))
}

func (p *page) focusOnQuestionControl(text, testID string) {
	p.evaluate(fmt.Sprintf(`(() => { document.querySelector(%q).focus(); return true })()`, p.onQuestion(text, testID)))
}

func TestUI_Answer_Cancel_ReturnsTheFocusAndKeepsTheQuestionOpen(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "Why Go?")
	presenter.clickOnQuestion("Why Go?", "answer-button")
	presenter.waitForFocusInQuestion("Why Go?", "answer-cancel-button")

	presenter.clickOnQuestion("Why Go?", "answer-cancel-button")

	presenter.waitForFocusInQuestion("Why Go?", "answer-button")
	if presenter.isVisible("answer-confirm") || presenter.isShownAsAnswered("Why Go?") {
		t.Error("want the confirmation gone and the question open")
	}
}

func TestUI_Answer_Confirm_ShowsItBelowTheOpenOnesAndMovesTheFocus(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "First?", "Second?")

	presenter.markAsAnswered("First?")

	presenter.waitForFocusOnQuestion("First?")
	if err := checkAbove(presenter, "Second?", "First?"); err != nil {
		t.Error(err)
	}
	if !presenter.isShownAsAnswered("First?") || presenter.questionState("First?", "vote-button", "disabled") != "true" {
		t.Error("want the label and a disabled vote button")
	}
	if got := presenter.questionState("First?", "answer-button", "tagName"); got != "undefined" {
		t.Errorf("the answered question still has a %s to mark it", got)
	}
	if presenter.questionState("Second?", "vote-button", "disabled") != "false" || presenter.isVisible("error") {
		t.Error("want the other question open and no error")
	}
}

func TestUI_Answer_OnlyOneConfirmationIsOpen(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "First?", "Second?")
	// All of the page fits, so no button is under the header that stays at the top.
	presenter.resize(800, 1400)
	presenter.clickOnQuestion("First?", "answer-button")

	presenter.clickOnQuestion("Second?", "answer-button")

	if presenter.questionState("First?", "answer-confirm", "hidden") != "true" || presenter.questionState("First?", "answer-button", "hidden") != "false" {
		t.Error("the first confirmation stayed open")
	}
	presenter.click("close-button")
	presenter.waitForFocus("close-cancel-button")
	if presenter.questionState("Second?", "answer-confirm", "hidden") != "true" {
		t.Error("a question's confirmation stayed open beside Close room's")
	}
	presenter.clickOnQuestion("First?", "answer-button")
	if presenter.isVisible("close-confirm") || !presenter.isVisible("close-button") {
		t.Error("Close room's confirmation stayed open")
	}
}

func TestUI_Answer_WhilePending_NoOtherConfirmationCanBeOpened(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "First?", "Second?")
	presenter.evaluate(holdMarkRequest)

	presenter.markAsAnswered("First?")

	for _, button := range []string{presenter.questionState("Second?", "answer-button", "disabled"), presenter.read(`String(document.querySelector('[data-testid="close-button"]').disabled)`), presenter.questionState("First?", "answer-confirm-button", "disabled")} {
		if button != "true" {
			t.Errorf("a button is disabled = %s while marking is pending", button)
		}
	}
	presenter.evaluate(releaseRequest)
	presenter.waitForFocusOnQuestion("First?")
	if presenter.questionState("Second?", "answer-button", "disabled") != "false" || presenter.read(`String(document.querySelector('[data-testid="close-button"]').disabled)`) != "false" {
		t.Error("the other buttons stayed disabled")
	}
}

func TestUI_Answer_Participant_HasNoControl(t *testing.T) {
	participant, _ := participantInUI(t)
	participant.fill("question-input", "Why Go?")
	participant.pressEnter("question-input")

	participant.waitForQuestions("Why Go?")

	if got := participant.read(`String(document.querySelectorAll('[data-testid^="answer-"]').length)`); got != "0" {
		t.Errorf("a participant's page has %s answering elements", got)
	}
}

func TestUI_Answer_RequestLost_KeepsTheConfirmationForAnotherTry(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "Why Go?")
	presenter.evaluate(loseMarkRequest)

	presenter.markAsAnswered("Why Go?")

	presenter.waitForText("error", "Could not reach the server")
	presenter.waitForFocusInQuestion("Why Go?", "answer-confirm-button")
	if presenter.isShownAsAnswered("Why Go?") {
		t.Error("the question is shown as answered")
	}
}

func TestUI_Answer_AnswerLost_ReloadsAndShowsTheMark(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "Why Go?")
	presenter.evaluate(loseMarkAnswer)

	presenter.markAsAnswered("Why Go?")

	presenter.waitForFocusOnQuestion("Why Go?")
	if !presenter.isShownAsAnswered("Why Go?") {
		t.Error("the question is not shown as answered")
	}
}

func TestUI_Answer_ReloadFails_WaitsForReloadRoom(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "Why Go?")
	presenter.evaluate(failNextLoad)
	presenter.markAsAnswered("Why Go?")
	presenter.text("reload-room-button")
	if got := presenter.questionState("Why Go?", "answer-confirm-button", "disabled"); got != "true" {
		t.Fatalf("confirm disabled = %s before the room is loaded", got)
	}

	presenter.click("reload-room-button")

	presenter.waitUntil("the mark is shown", fmt.Sprintf(answeredShown, presenter.onQuestion("Why Go?", "answered-label")))
}

func TestUI_Answer_KeyRefused_BecomesAParticipant(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "Why Go?")
	presenter.evaluate(fmt.Sprintf(answerMarkWith, onlyPresenterMessage, http.StatusForbidden))

	presenter.markAsAnswered("Why Go?")

	presenter.waitForFocus("presenter-lost")
	presenter.waitForText("error", onlyPresenterMessage)
	if got := presenter.read(`String(document.querySelectorAll('[data-testid^="answer-"]:not([data-testid="answered-label"])').length)`); got != "0" {
		t.Errorf("%s answering elements are left", got)
	}
	if presenter.stored("presenterKey:"+opened.Code) != "" {
		t.Error("the refused key is still stored")
	}
}

func TestUI_Answer_KeyMissing_KeepsTheStoredKey(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "Why Go?")
	presenter.evaluate(fmt.Sprintf(answerMarkWith, onlyPresenterMessage, http.StatusUnauthorized))

	presenter.markAsAnswered("Why Go?")

	presenter.waitForText("error", onlyPresenterMessage)
	presenter.waitForFocusInQuestion("Why Go?", "answer-confirm-button")
	if presenter.stored("presenterKey:"+opened.Code) == "" || presenter.isVisible("presenter-lost") {
		t.Error("want the key kept and the presenter view")
	}
}

func TestUI_Answer_UnknownQuestion_LoadsTheRoomAgain(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "Why Go?")
	postOverHTTP(t, presenter.ui, presenter.text("room-code"), "Posted since?")
	presenter.evaluate(fmt.Sprintf(answerMarkWith, questionNotFoundMessage, http.StatusNotFound))

	presenter.markAsAnswered("Why Go?")

	presenter.questionID("Posted since?")
	presenter.waitForText("error", questionNotFoundMessage)
}

func TestUI_Answer_ClosedRoom_CanStillBeMarked(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "Why Go?")
	closeOverHTTP(t, presenter.ui, opened)
	presenter.reload()

	presenter.markAsAnswered("Why Go?")

	presenter.waitForFocusOnQuestion("Why Go?")
	if !presenter.isShownAsAnswered("Why Go?") {
		t.Error("the question is not shown as answered")
	}
}

func TestUI_Answer_RoomClosesMeanwhile_LeavesTheFocusOnTheMarkButton(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "First?", "Second?")
	closeOverHTTP(t, presenter.ui, opened)
	presenter.focusOnQuestionControl("First?", "answer-button")

	// The refused vote loads the room, which is now closed.
	presenter.pressInScript("Second?", "vote-button")

	presenter.text("closed-notice")
	presenter.waitForFocusInQuestion("First?", "answer-button")
}

func TestUI_Answer_MarkedElsewhere_MovesTheFocusFromTheVoteButtonToTheQuestion(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "First?", "Second?")
	markOverHTTP(t, presenter.ui, opened, presenter.questionID("First?"))

	presenter.clickVote("First?")

	presenter.waitForFocusOnQuestion("First?")
	presenter.waitForText("error", questionAnsweredMessage)
	if presenter.questionState("First?", "vote-button", "disabled") != "true" {
		t.Error("the vote button of the answered question is usable")
	}
}

func TestUI_Answer_MarkedElsewhere_LeavesOtherFocusAlone(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "First?", "Second?")
	markOverHTTP(t, presenter.ui, opened, presenter.questionID("First?"))
	presenter.focusOnQuestionControl("Second?", "answer-button")

	// The vote loads the room again, which shows the mark.
	presenter.pressInScript("Second?", "vote-button")

	presenter.expectVote(t, "Second?", true, "Upvote, 1 vote")
	presenter.waitForFocusInQuestion("Second?", "answer-button")
}

func TestUI_Answer_Colours_StayReadableInBothSchemes(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "First?", "Second?")
	markOverHTTP(t, presenter.ui, opened, presenter.questionID("First?"))
	presenter.reload()
	presenter.waitUntil("the mark is shown", fmt.Sprintf(answeredShown, presenter.onQuestion("First?", "answered-label")))
	colour := func(text, testID string) string {
		return presenter.read(fmt.Sprintf(`getComputedStyle(document.querySelector(%q)).color`, presenter.onQuestion(text, testID)))
	}
	for _, scheme := range []string{"light", "dark"} {
		if scheme == "dark" {
			presenter.useDarkColours()
		}
		if colour("First?", "question-text") == colour("Second?", "question-text") {
			t.Errorf("%s: the answered question is not muted", scheme)
		}
		// The counts keep the colour of an open question's text.
		if got, want := colour("First?", "vote-count"), colour("Second?", "question-text"); got != want {
			t.Errorf("%s: the count is %s, want %s", scheme, got, want)
		}
		if got := presenter.read(fmt.Sprintf(contrastOfText, presenter.onQuestion("First?", "question-text"))); got != "true" {
			t.Errorf("%s: the muted text has too little contrast", scheme)
		}
	}
}

func TestUI_Answer_NarrowScreen_DoesNotScrollSideways(t *testing.T) {
	presenter, _ := presenterWithQuestions(t, "Why Go?")
	presenter.resize(360, 800)

	presenter.clickOnQuestion("Why Go?", "answer-button")

	if got := presenter.read(scrollsSideways); got != "false" {
		t.Error("the open confirmation makes the page scroll sideways")
	}
}
