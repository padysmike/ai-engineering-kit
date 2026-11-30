package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// slowReloads makes each load of the room reach the server 800 ms late, so the
// room can change while a button waits for it.
const slowReloads = `(() => { const real = window.fetch; window.reloading = false; window.fetch = (path, options) => { if (options.method !== "GET") return real(path, options); window.reloading = true; return new Promise(resolve => setTimeout(resolve, 800)).then(() => real(path, options)) }; return true })()`

// closableVoterInUI opens a room with one question, joins it on one device and
// returns the page and what closes the room.
func closableVoterInUI(t *testing.T) (*page, func()) {
	t.Helper()
	ui := startUI(t)
	response, err := http.Post(ui.url+"/api/rooms", "", nil)
	if err != nil {
		t.Fatalf("opening a room: %v", err)
	}
	defer func() { _ = response.Body.Close() }()
	var opened openedRoomResponse
	if err := json.NewDecoder(response.Body).Decode(&opened); err != nil {
		t.Fatalf("opening a room: %v", err)
	}
	postOverHTTP(t, ui, opened.Code, "Why Go?")
	voter := ui.visitor()
	voter.open("/#/rooms/" + opened.Code)
	voter.waitForText("room-code", opened.Code)
	return voter, func() { closeOverHTTP(t, ui, opened) }
}

func (p *page) expectDisabledVote(t *testing.T, pressed bool) {
	t.Helper()
	if got := p.voteButton("Why Go?", "disabled"); got != "true" {
		t.Errorf("disabled = %s in a closed room", got)
	}
	if p.votePressed("Why Go?") != pressed {
		t.Errorf("pressed = %t, want %t", !pressed, pressed)
	}
}

func TestUI_ClosedRoom_VoteButtons_AreDisabledAndStillShowTheVote(t *testing.T) {
	voter, closeRoom := closableVoterInUI(t)
	voter.clickVote("Why Go?")
	voter.expectVote(t, "Why Go?", true, "Upvote, 1 vote")
	closeRoom()

	voter.reload()

	voter.text("closed-notice")
	voter.expectDisabledVote(t, true)
}

// The final counts must be as readable as the questions, so a disabled vote
// button must not be faded.
func TestUI_ClosedRoom_VoteButtons_KeepTheTextColourOfTheQuestions(t *testing.T) {
	voter, closeRoom := closableVoterInUI(t)
	postOverHTTP(t, voter.ui, voter.text("room-code"), "Not voted?")
	voter.reload()
	voter.clickVote("Why Go?")
	voter.expectVote(t, "Why Go?", true, "Upvote, 1 vote")
	closeRoom()

	voter.reload()

	voter.text("closed-notice")
	colourAndOpacity := func(selector string) string {
		return voter.read(fmt.Sprintf(`(e => getComputedStyle(e).color + " opacity " + getComputedStyle(e).opacity)(document.querySelector(%q))`, selector))
	}
	for _, question := range []string{"Why Go?", "Not voted?"} {
		want := colourAndOpacity(voter.onQuestion(question, "question-text"))
		for _, part := range []string{"vote-button", "vote-count"} {
			if got := colourAndOpacity(voter.onQuestion(question, part)); got != want {
				t.Errorf("%s, %s: %s, want %s as the question", question, part, got, want)
			}
		}
		if got := voter.voteButton(question, "disabled"); got != "true" {
			t.Errorf("%s: disabled = %s", question, got)
		}
	}
	if !voter.votePressed("Why Go?") || voter.votePressed("Not voted?") {
		t.Error("want one pressed and one unpressed vote")
	}
}

func TestUI_ClosedRoom_VoteFromAStalePage_EndsDisabledWithTheFocusOnTheNotice(t *testing.T) {
	voter, closeRoom := closableVoterInUI(t)
	withoutLiveUpdates(voter, voter.text("room-code"))
	closeRoom()

	voter.clickVote("Why Go?")

	voter.waitForFocus("closed-notice")
	voter.waitForText("error", "The room is closed")
	voter.expectDisabledVote(t, false)
}

func TestUI_ClosedRoom_ClosingWhileAVoteWaits_MovesTheFocusToTheNotice(t *testing.T) {
	voter, closeRoom := closableVoterInUI(t)
	withoutLiveUpdates(voter, voter.text("room-code"))
	voter.evaluate(slowReloads)
	voter.clickVote("Why Go?")
	// The reload starts only after the server has accepted the vote.
	voter.waitUntil("the room is being loaded again", `window.reloading`)

	closeRoom()

	voter.waitForFocus("closed-notice")
	voter.expectDisabledVote(t, true)
}

func TestUI_ClosedRoom_PersonMovedOn_TheFocusStaysWithThem(t *testing.T) {
	voter, closeRoom := closableVoterInUI(t)
	withoutLiveUpdates(voter, voter.text("room-code"))
	closeRoom()
	voter.evaluate(slowReloads)
	voter.clickVote("Why Go?")
	voter.waitForText("error", "The room is closed")

	voter.evaluate(`(() => { document.querySelector('[data-testid="error-dismiss"]').focus(); return true })()`)

	voter.text("closed-notice")
	if got := voter.focusedTestID(); got != "error-dismiss" {
		t.Errorf("focus is on %q, want it left on error-dismiss", got)
	}
	voter.expectDisabledVote(t, false)
}
