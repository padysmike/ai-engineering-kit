package main

import (
	"fmt"
	"testing"
)

func TestUI_ClosedRules_MarkInAClosedRoom_ReachesAWatcherAndKeepsWhatTheyChose(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "First?", "Second?")
	participant := presenter.ui.visitor()
	participant.open("/#/rooms/" + opened.Code)
	participant.waitForText("room-code", opened.Code)
	participant.clickVote("First?")
	participant.expectVote(t, "First?", true, "Upvote, 1 vote")
	participant.tapReaction("First?", "👍")
	participant.expectReaction(t, "First?", "👍", true, "👍 reaction, 1")
	closeOverHTTP(t, presenter.ui, opened)
	participant.text("closed-notice")
	// The presenter's page has no live updates; loaded anew, it shows the closed
	// room.
	presenter.reload()
	presenter.text("closed-notice")

	presenter.markAsAnswered("First?")

	participant.waitUntil("the mark is shown", fmt.Sprintf(answeredShown, participant.onQuestion("First?", "answered-label")))
	if got := participant.usableToggles("First?"); got != "0 of 6" {
		t.Errorf("usable buttons: %s", got)
	}
	if !participant.votePressed("First?") || !participant.reactionPressed("First?", "👍") {
		t.Error("the page no longer shows what this browser chose")
	}
	style := func(text, testID string) string {
		return participant.read(fmt.Sprintf(`(() => { const s = getComputedStyle(document.querySelector(%q)); return s.color + " " + s.opacity })()`,
			participant.onQuestion(text, testID)))
	}
	for _, count := range []string{"vote-count", "reaction-thumbs-up-count", "reaction-clap-count"} {
		if got, want := style("First?", count), style("Second?", "question-text"); got != want {
			t.Errorf("%s is %s, want %s", count, got, want)
		}
	}
}

func TestUI_ClosedRules_RefusedReactionFromAStalePage_EndsFrozenWithTheFocusOnTheNotice(t *testing.T) {
	participant, closeRoom := closableVoterInUI(t)
	withoutLiveUpdates(participant, participant.text("room-code"))
	closeRoom()

	participant.tapReaction("Why Go?", "👍")

	participant.waitForFocus("closed-notice")
	participant.waitForText("error", roomClosedMessage)
	if got := participant.usableToggles("Why Go?"); got != "0 of 6" {
		t.Errorf("usable buttons: %s", got)
	}
	if participant.reactionPressed("Why Go?", "👍") {
		t.Error("the refused reaction is shown as this browser's")
	}
}
