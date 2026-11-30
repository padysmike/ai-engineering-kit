package main

import (
	"fmt"
	"testing"
	"time"
)

// holdReactionAnswer lets the server take a reaction and keeps its answer back
// until the test releases it.
const holdReactionAnswer = `(() => { const real = window.fetch; window.fetch = (path, options) => path.includes("/reactions/") ? real(path, options).then(response => new Promise(resolve => window.release = () => { window.released = true; resolve(response) })) : real(path, options); return true })()`

// usableToggles counts the vote and reaction buttons of one question that can be
// tapped, out of all of them.
func (p *page) usableToggles(text string) string {
	return p.read(fmt.Sprintf(`(() => { const all = [...document.querySelectorAll('[data-question-id="%s"] button.vote, [data-question-id="%s"] button.reaction')]; return all.filter(b => !b.disabled).length + " of " + all.length })()`,
		p.questionID(text), p.questionID(text)))
}

// pendingReaction taps 👍 and keeps the request pending after the page has shown
// its result.
func pendingReaction(p *page, text string) {
	p.evaluate(holdReactionAnswer)
	p.focusReaction(text, "👍")
	p.tapReaction(text, "👍")
	p.waitUntil("the reaction is shown", fmt.Sprintf(`document.querySelector(%q).textContent === "1"`,
		p.onQuestion(text, "reaction-thumbs-up-count")))
}

func (p *page) releaseAndSettle() {
	p.evaluate(releaseRequest)
	p.waitUntil("the answer has arrived", `window.released === true`)
	time.Sleep(300 * time.Millisecond)
}

func TestUI_LiveReaction_QuestionAnsweredWhilePending_StaysFrozenAndFocused(t *testing.T) {
	presenter, opened := liveRoomWithQuestions(t, "First?", "Second?")
	pendingReaction(presenter, "First?")

	markOverHTTP(t, presenter.ui, opened, presenter.questionID("First?"))

	presenter.waitForFocusOnQuestion("First?")
	presenter.releaseAndSettle()
	presenter.waitForFocusOnQuestion("First?")
	if got := presenter.usableToggles("First?"); got != "0 of 6" {
		t.Errorf("usable buttons of the answered question: %s", got)
	}
	if got := presenter.usableToggles("Second?"); got != "6 of 6" {
		t.Errorf("usable buttons of the open question: %s", got)
	}
	if !presenter.reactionPressed("First?", "👍") || presenter.isVisible("error") {
		t.Error("want the reaction still shown as this browser's, and no error")
	}
}

func TestUI_LiveReaction_RoomClosesWhilePending_MovesTheFocusToTheNotice(t *testing.T) {
	presenter, opened := liveRoomWithQuestions(t, "Why Go?")
	pendingReaction(presenter, "Why Go?")

	closeOverHTTP(t, presenter.ui, opened)

	presenter.waitForFocus("closed-notice")
	presenter.releaseAndSettle()
	presenter.waitForFocus("closed-notice")
	if got := presenter.usableToggles("Why Go?"); got != "0 of 6" {
		t.Errorf("usable buttons: %s", got)
	}
}

func TestUI_LiveReaction_RoomCloses_LeavesTheFocusOnTheMarkButton(t *testing.T) {
	presenter, opened := liveRoomWithQuestions(t, "Why Go?")
	presenter.focusOnQuestionControl("Why Go?", "answer-button")

	closeOverHTTP(t, presenter.ui, opened)

	presenter.text("closed-notice")
	presenter.waitForFocusInQuestion("Why Go?", "answer-button")
}

func TestUI_LiveReaction_FromAnotherBrowser_LeavesTheConfirmationOpen(t *testing.T) {
	presenter, opened := liveRoomWithQuestions(t, "Why Go?")
	presenter.clickOnQuestion("Why Go?", "answer-button")
	presenter.waitForFocusInQuestion("Why Go?", "answer-cancel-button")
	other := presenter.ui.visitor()
	other.open("/#/rooms/" + opened.Code)
	other.waitForText("room-code", opened.Code)

	other.tapReaction("Why Go?", "👏")

	presenter.waitUntil("the reaction has arrived", fmt.Sprintf(`document.querySelector(%q).textContent === "1"`,
		presenter.onQuestion("Why Go?", "reaction-clap-count")))
	presenter.waitForFocusInQuestion("Why Go?", "answer-cancel-button")
	if presenter.questionState("Why Go?", "answer-confirm", "hidden") != "false" {
		t.Error("the reaction closed the confirmation")
	}
}
