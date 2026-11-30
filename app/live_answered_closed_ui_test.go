package main

import "testing"

// holdPostAnswer lets the server take a post and keeps its answer back until
// the test releases it.
const holdPostAnswer = `(() => { const real = window.fetch; window.fetch = (path, options) => options.method === "POST" ? real(path, options).then(response => new Promise(resolve => window.release = () => resolve(response))) : real(path, options); return true })()`

// postPendingAsTheRoomCloses posts a question that the server accepts, may type
// on, and closes the room while the page still waits for the post's answer.
func postPendingAsTheRoomCloses(t *testing.T, typedSince string) *page {
	t.Helper()
	participant, closeRoom := participantAndKey(t)
	participant.evaluate(holdPostAnswer)
	participant.fill("question-input", "Just in time?")
	participant.click("post-button")
	participant.waitForQuestions("Just in time?")
	if typedSince != "" {
		participant.paste("question-input", typedSince)
	}
	closeRoom()
	participant.waitForFocus("closed-notice")
	return participant
}

func (p *page) expectWaitingForThePost(t *testing.T) {
	t.Helper()
	if err := p.offersNoQuestionForm(); err != nil {
		t.Error(err)
	}
	if p.isVisible("unsent-draft") {
		t.Error("the text is called unsent while its post is pending")
	}
	if got := p.read(postStatusText); got != "" {
		t.Errorf("status = %q before the post is answered", got)
	}
}

func (p *page) expectSentAndStillOnTheNotice(t *testing.T) {
	t.Helper()
	p.waitForText("post-status", "Question sent")
	p.waitForQuestions("Just in time?")
	if got := p.focusedTestID(); got != "closed-notice" {
		t.Errorf("focus is on %q, want the closed notice", got)
	}
	if p.isVisible("error") {
		t.Errorf("the page shows the error %q", p.text("error"))
	}
}

func TestUI_LiveClose_WhileASuccessfulPostIsPending_SaysSentAndKeepsNothingAsUnsent(t *testing.T) {
	participant := postPendingAsTheRoomCloses(t, "")
	participant.expectWaitingForThePost(t)

	participant.evaluate(releaseRequest)

	participant.expectSentAndStillOnTheNotice(t)
	if participant.isVisible("unsent-draft") || participant.value("question-input") != "" {
		t.Errorf("the sent text is kept: field %q", participant.value("question-input"))
	}
}

func TestUI_LiveClose_TypedOnWhileTheSuccessfulPostWasPending_KeepsTheNewTextAsUnsent(t *testing.T) {
	participant := postPendingAsTheRoomCloses(t, "And one more?")
	participant.expectWaitingForThePost(t)

	participant.evaluate(releaseRequest)

	participant.expectSentAndStillOnTheNotice(t)
	participant.waitForText("unsent-draft", "And one more?")
	if got := participant.read(unsentHeading); got != "Your question was not sent:" {
		t.Errorf("heading = %q", got)
	}
}
