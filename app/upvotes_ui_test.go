package main

import (
	"testing"
)

const (
	markFirstUpvoteButton   = `(() => { window.markedUpvote = document.querySelector('[data-testid="upvote"]'); return !!window.markedUpvote })()`
	firstUpvoteButtonIsSame = `document.querySelector('[data-testid="upvote"]') === window.markedUpvote`
	alreadyUpvotedMessage   = "You have already upvoted this question"
)

// roomWithQuestionsInUI creates a room in a host's tab, asks the questions
// there in order, and joins a participant who sees them all.
func roomWithQuestionsInUI(t *testing.T, ui *uiServer, texts ...string) (host, participant *page) {
	t.Helper()
	host, code := createRoomInUI(t, ui)
	for _, text := range texts {
		host.fill("question-input", text)
		host.click("ask-question")
		host.waitForQuestion(text, 0)
	}
	participant = joinRoomInUI(t, ui, code)
	participant.waitForQuestionTexts(texts)
	return host, participant
}

func TestUI_Room_ParticipantUpvotesNewerQuestion_CountRisesAndItMovesFirst(t *testing.T) {
	ui := startUI(t)
	_, participant := roomWithQuestionsInUI(t, ui, "Older question", "Newer question")

	participant.upvote("Newer question")

	participant.waitForQuestionList([][]string{{"Newer question", "1"}, {"Older question", "0"}})
}

func TestUI_Room_ParticipantUpvotesTwice_AlertSaysAlreadyUpvotedUntilNextSuccess(t *testing.T) {
	ui := startUI(t)
	host, participant := roomWithQuestionsInUI(t, ui, "Only question")
	participant.upvote("Only question")
	participant.waitForQuestion("Only question", 1)

	participant.upvote("Only question")

	participant.waitForText("error", alreadyUpvotedMessage)
	participant.waitForQuestion("Only question", 1)
	host.fill("question-input", "Another question")
	host.click("ask-question")
	participant.upvote("Another question")
	participant.waitForQuestion("Another question", 1)
	if participant.isVisible("error") {
		t.Errorf("error still shown after a successful upvote: %q", participant.text("error"))
	}
}

// The list is redrawn every second; a redraw that replaced the buttons could
// swallow a click that lands between two polls.
func TestUI_Room_ListIsRedrawnByPolling_UpvoteButtonStaysTheSameAndCounts(t *testing.T) {
	ui := startUI(t)
	_, participant := roomWithQuestionsInUI(t, ui, "Popular question")
	participant.evaluate(markFirstUpvoteButton)
	participant.evaluate(countRoomReads)
	participant.evaluate(`new Promise(resolve => { const wait = () => window.roomReads >= 2 ? resolve(true) : setTimeout(wait, 50); wait() })`)

	sameButton := readOnPage[bool](participant, firstUpvoteButtonIsSame)
	participant.upvote("Popular question")

	if !sameButton {
		t.Error("polling replaced the upvote button instead of updating its question in place")
	}
	participant.waitForQuestion("Popular question", 1)
}
