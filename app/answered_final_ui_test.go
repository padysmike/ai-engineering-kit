package main

import (
	"fmt"
	"testing"
)

func TestUI_AnsweredIsFinal_RefusedReactionFromAStalePage_FreezesWhatIsShown(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "Why Go?")
	participant := presenter.ui.visitor()
	withoutLiveUpdates(participant, opened.Code)
	participant.clickVote("Why Go?")
	participant.expectVote(t, "Why Go?", true, "Upvote, 1 vote")
	participant.tapReaction("Why Go?", "👍")
	participant.expectReaction(t, "Why Go?", "👍", true, "👍 reaction, 1")
	markOverHTTP(t, presenter.ui, opened, participant.questionID("Why Go?"))

	participant.tapReaction("Why Go?", "👏")

	participant.waitUntil("the mark is shown", fmt.Sprintf(answeredShown, participant.onQuestion("Why Go?", "answered-label")))
	participant.waitForText("error", questionAnsweredMessage)
	if got := participant.usableToggles("Why Go?"); got != "0 of 6" {
		t.Errorf("usable buttons: %s", got)
	}
	if !participant.votePressed("Why Go?") || !participant.reactionPressed("Why Go?", "👍") || participant.reactionPressed("Why Go?", "👏") {
		t.Error("want the earlier vote and reaction shown, and not the refused one")
	}
}

func TestUI_AnsweredIsFinal_Counts_KeepTheTextColourOfOpenQuestions(t *testing.T) {
	presenter, opened := presenterWithQuestions(t, "First?", "Second?")
	markOverHTTP(t, presenter.ui, opened, presenter.questionID("First?"))
	presenter.reload()
	presenter.waitUntil("the mark is shown", fmt.Sprintf(answeredShown, presenter.onQuestion("First?", "answered-label")))
	style := func(text, testID string) string {
		return presenter.read(fmt.Sprintf(`(() => { const s = getComputedStyle(document.querySelector(%q)); return s.color + " " + s.opacity })()`,
			presenter.onQuestion(text, testID)))
	}
	counts := []string{"vote-count"}
	for _, testID := range reactionTestIDs {
		counts = append(counts, testID+"-count")
	}
	for _, scheme := range []string{"light", "dark"} {
		if scheme == "dark" {
			presenter.useDarkColours()
		}
		for _, count := range counts {
			if got, want := style("First?", count), style("Second?", "question-text"); got != want {
				t.Errorf("%s: %s is %s, want %s", scheme, count, got, want)
			}
		}
	}
}
