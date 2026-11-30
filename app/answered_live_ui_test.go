package main

import (
	"fmt"
	"net/http"
	"testing"
	"time"
)

const (
	// holdMarkAnswer lets the server mark the question and keeps its answer back
	// until the test releases it.
	holdMarkAnswer = `(() => { const real = window.fetch; window.fetch = (path, options) => path.endsWith("/answered") ? real(path, options).then(response => new Promise(resolve => window.release = () => { window.released = true; resolve(response) })) : real(path, options); return true })()`
	// countLoads counts the loads of the room that the page asks for.
	countLoads          = `(() => { const real = window.fetch; window.loadsAsked = 0; window.fetch = (path, options) => { if (options.method === "GET") window.loadsAsked++; return real(path, options) }; return true })()`
	closeButtonDisabled = `String(document.querySelector('[data-testid="close-button"]').disabled)`
)

// liveRoomWithQuestions opens a room whose presenter's page is live and shows
// the questions.
func liveRoomWithQuestions(t *testing.T, texts ...string) (*page, openedRoomResponse) {
	t.Helper()
	presenter, code := livePresenterInUI(t)
	for _, text := range texts {
		postOverHTTP(t, presenter.ui, code, text)
	}
	presenter.waitForQuestions(texts...)
	return presenter, openedRoomResponse{Code: code, PresenterKey: presenter.stored("presenterKey:" + code)}
}

func upvoteOverHTTP(t *testing.T, ui *uiServer, code, questionID string) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPut, ui.url+"/api/rooms/"+code+"/questions/"+questionID+"/vote", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set(browserIDHeader, testBrowserID)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("upvoting: %v", err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("upvoting answered %d", response.StatusCode)
	}
}

func TestUI_LiveAnswer_TakesTheResultFromTheSocket(t *testing.T) {
	presenter, _ := liveRoomWithQuestions(t, "Why Go?")
	presenter.evaluate(countLoads)

	presenter.markAsAnswered("Why Go?")

	presenter.waitForFocusOnQuestion("Why Go?")
	// A load for the result would have come by now, 2 s after the answer.
	time.Sleep(2500 * time.Millisecond)
	if got := presenter.number(`window.loadsAsked`); got != 0 {
		t.Errorf("the page loaded the room %d times", got)
	}
}

func TestUI_LiveAnswer_UpdateBeforeTheAnswer_FreesTheOthersAndKeepsTheLaterFocus(t *testing.T) {
	presenter, _ := liveRoomWithQuestions(t, "First?", "Second?")
	presenter.evaluate(holdMarkAnswer)

	presenter.markAsAnswered("First?")

	// The socket shows the mark while the request is still pending.
	presenter.waitForFocusOnQuestion("First?")
	if presenter.questionState("Second?", "answer-button", "disabled") != "false" || presenter.read(closeButtonDisabled) != "false" {
		t.Error("the other buttons wait for a request whose controls are gone")
	}
	presenter.clickOnQuestion("Second?", "answer-button")
	presenter.waitForFocusInQuestion("Second?", "answer-cancel-button")
	presenter.evaluate(releaseRequest)
	presenter.waitUntil("the answer has arrived", `window.released === true`)
	time.Sleep(300 * time.Millisecond)

	presenter.waitForFocusInQuestion("Second?", "answer-cancel-button")
	if presenter.questionState("Second?", "answer-confirm", "hidden") != "false" || presenter.isVisible("error") {
		t.Error("the finished request disturbed the next confirmation")
	}
}

func TestUI_LiveAnswer_UpdatesThatReorder_LeaveTheConfirmationOpenAndThePageInPlace(t *testing.T) {
	texts := make([]string, 12)
	for i := range texts {
		texts[i] = fmt.Sprintf("Question %d?", i+1)
	}
	presenter, opened := liveRoomWithQuestions(t, texts...)
	presenter.clickOnQuestion("Question 6?", "answer-button")
	presenter.waitForFocusInQuestion("Question 6?", "answer-cancel-button")
	presenter.evaluate(`(() => { window.scrollTo(0, 300); return true })()`)
	before := presenter.number(`Math.round(window.scrollY)`)

	// A vote moves the question with the confirmation to the top.
	upvoteOverHTTP(t, presenter.ui, opened.Code, presenter.questionID("Question 6?"))

	presenter.waitUntil("the question has moved up", `document.querySelector('[data-testid="question-text"]').textContent === "Question 6?"`)
	presenter.waitForFocusInQuestion("Question 6?", "answer-cancel-button")
	if presenter.questionState("Question 6?", "answer-confirm", "hidden") != "false" {
		t.Error("the update closed the confirmation")
	}
	if after := presenter.number(`Math.round(window.scrollY)`); before == 0 || after != before {
		t.Errorf("scroll = %d, was %d", after, before)
	}
}

func TestUI_LiveAnswer_MarkedElsewhereDuringTheConfirmation_MovesTheFocusToTheQuestion(t *testing.T) {
	presenter, opened := liveRoomWithQuestions(t, "First?", "Second?")
	presenter.clickOnQuestion("First?", "answer-button")
	presenter.waitForFocusInQuestion("First?", "answer-cancel-button")

	markOverHTTP(t, presenter.ui, opened, presenter.questionID("First?"))

	presenter.waitForFocusOnQuestion("First?")
	if presenter.questionState("First?", "answer-confirm", "hidden") != "undefined" {
		t.Error("the confirmation of an answered question stayed")
	}
}

func TestUI_LiveAnswer_ClosingShownBeforeItsAnswer_LeavesMarkingUsableAfterIt(t *testing.T) {
	presenter, _ := liveRoomWithQuestions(t, "Why Go?")

	presenter.confirmClosing()

	presenter.waitForFocus("closed-notice")
	presenter.waitUntil("marking is usable", fmt.Sprintf(`!document.querySelector(%q).disabled`, presenter.onQuestion("Why Go?", "answer-button")))
	presenter.markAsAnswered("Why Go?")
	presenter.waitForFocusOnQuestion("Why Go?")
}
