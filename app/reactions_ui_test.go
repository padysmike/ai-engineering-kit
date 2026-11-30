package main

import (
	"fmt"
	"strings"
	"testing"
)

// expectReaction waits until a button is usable and has the accessible name,
// then checks whether it is pressed.
func (p *page) expectReaction(t *testing.T, text, emoji string, pressed bool, label string) {
	t.Helper()
	p.waitUntil("the button says "+label, fmt.Sprintf(
		`(() => { const b = document.querySelector(%q); return !b.disabled && b.getAttribute("aria-label") === %q })()`,
		p.onQuestion(text, reactionTestIDs[emoji]), label))
	if p.reactionPressed(text, emoji) != pressed {
		t.Errorf("%s pressed = %t, want %t", emoji, !pressed, pressed)
	}
}

func (p *page) focusReaction(text, emoji string) {
	p.evaluate(fmt.Sprintf(`(() => { document.querySelector(%q).focus(); return true })()`, p.onQuestion(text, reactionTestIDs[emoji])))
}

func TestUI_Reaction_AddAndRemove_ShowStateCountAndName(t *testing.T) {
	_, reader, _ := voterInUI(t, "Why Go?")
	// Every emoji travels encoded in the path, and none of them votes.
	for _, emoji := range reactionEmojis {
		reader.expectReaction(t, "Why Go?", emoji, false, emoji+" reaction, 0")
		reader.tapReaction("Why Go?", emoji)
		reader.expectReaction(t, "Why Go?", emoji, true, emoji+" reaction, 1")
	}
	reader.reload()
	reader.expectReaction(t, "Why Go?", "❤️", true, "❤️ reaction, 1")

	reader.tapReaction("Why Go?", "❤️")

	reader.expectReaction(t, "Why Go?", "❤️", false, "❤️ reaction, 0")
	reader.expectReaction(t, "Why Go?", "👏", true, "👏 reaction, 1")
	reader.expectVote(t, "Why Go?", false, "Upvote, 0 votes")
}

func TestUI_Reaction_PendingButton_LeavesTheOthersUsableAndSendsOnce(t *testing.T) {
	_, reader, code := voterInUI(t, "Why Go?")
	withoutLiveUpdates(reader, code)
	reader.evaluate(countRequests)
	reader.evaluate(slowReloads)

	reader.tapReaction("Why Go?", "👍")
	reader.tapReaction("Why Go?", "👍")

	if reader.reactionButton("Why Go?", "👍", "disabled") != "true" {
		t.Error("the tapped button is usable while its result is not shown")
	}
	if reader.reactionButton("Why Go?", "👏", "disabled") != "false" || reader.voteButton("Why Go?", "disabled") != "false" {
		t.Error("another button of the question is disabled")
	}
	reader.expectReaction(t, "Why Go?", "👍", true, "👍 reaction, 1")
	if got := reader.read(`String(window.sent.PUT) + " " + String(window.sent.DELETE ?? 0)`); got != "1 0" {
		t.Errorf("PUT and DELETE sent = %s, want 1 0", got)
	}
}

func TestUI_Reaction_FromAnotherPerson_ArrivesAndKeepsTheFocus(t *testing.T) {
	ui, reader, code := voterInUI(t, "Why Go?")
	other := ui.visitor()
	other.open("/#/rooms/" + code)
	other.waitForText("room-code", code)
	reader.focusReaction("Why Go?", "🤔")

	other.tapReaction("Why Go?", "👍")

	reader.expectReaction(t, "Why Go?", "👍", false, "👍 reaction, 1")
	if got := reader.focusedTestID(); got != "reaction-thinking" {
		t.Errorf("focus is on %q, want reaction-thinking", got)
	}
}

func TestUI_Reaction_RoomCloses_DisablesReadablyAndMovesTheFocus(t *testing.T) {
	reader, closeRoom := closableVoterInUI(t)
	reader.tapReaction("Why Go?", "👍")
	reader.expectReaction(t, "Why Go?", "👍", true, "👍 reaction, 1")
	reader.focusReaction("Why Go?", "👍")

	closeRoom()

	reader.waitForFocus("closed-notice")
	for _, emoji := range []string{"👍", "👏"} {
		if reader.reactionButton("Why Go?", emoji, "disabled") != "true" {
			t.Errorf("%s is usable in a closed room", emoji)
		}
		// The count must not be faded: it has the colour of the question's text.
		colours := fmt.Sprintf(`(() => { const style = e => getComputedStyle(e).color + " " + getComputedStyle(e).opacity; return String(style(document.querySelector(%q)) === style(document.querySelector('[data-testid="question-text"]'))) })()`,
			reader.onQuestion("Why Go?", reactionTestIDs[emoji]+"-count"))
		if reader.read(colours) != "true" {
			t.Errorf("the count of %s is faded", emoji)
		}
	}
	if !reader.reactionPressed("Why Go?", "👍") || reader.reactionPressed("Why Go?", "👏") {
		t.Error("a closed room no longer shows what this browser reacted with")
	}
}

func TestUI_Reaction_OnAPhone_WrapsWithTargetsLargeEnough(t *testing.T) {
	_, reader, _ := voterInUI(t, strings.Repeat("averylongword", 12))
	reader.resize(360, 640)
	for _, emoji := range reactionEmojis {
		reader.tapReaction(strings.Repeat("averylongword", 12), emoji)
		reader.expectReaction(t, strings.Repeat("averylongword", 12), emoji, true, emoji+" reaction, 1")
	}

	small := reader.read(`JSON.stringify(Array.from(document.querySelectorAll(".reaction"), b => b.getBoundingClientRect()).filter(box => box.width < 44 || box.height < 44 || box.right > innerWidth))`)

	if small != "[]" || reader.read(scrollsSideways) != "false" {
		t.Errorf("buttons too small or off the screen: %s, sideways = %s", small, reader.read(scrollsSideways))
	}
}
