package main

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
)

const (
	// countRequests counts the page's requests by method.
	countRequests = `(() => { const real = window.fetch; window.sent = {}; window.fetch = (path, options) => { window.sent[options.method] = (window.sent[options.method] ?? 0) + 1; return real(path, options) }; return true })()`
	// slowLoads asks the server at once but hands over the first load of the
	// room after 600 ms and the second after 2 s, so the older arrives first.
	slowLoads = `(() => { const real = window.fetch; let loads = 0; window.delivered = 0; window.fetch = (path, options) => { const answer = real(path, options); if (options.method !== "GET") return answer; const wait = ++loads === 1 ? 600 : 2000; return answer.then(response => new Promise(resolve => setTimeout(() => { window.delivered++; resolve(response) }, wait))) }; return true })()`
	// refuseVotes answers votes with a refusal and counts the loads that follow.
	refuseVotes = `(() => { const real = window.fetch; window.loads = 0; window.fetch = (path, options) => { if (path.endsWith("/vote")) return Promise.resolve(new Response(JSON.stringify({ message: "The question is answered" }), { status: 409 })); return real(path, options).then(response => { window.loads++; return response }) }; return true })()`
)

// voterInUI opens a room with the questions and joins it on one device.
func voterInUI(t *testing.T, questions ...string) (*uiServer, *page, string) {
	t.Helper()
	ui := startUI(t)
	code := openRoomOverHTTP(t, ui)
	for _, text := range questions {
		postOverHTTP(t, ui, code, text)
	}
	voter := ui.visitor()
	voter.open("/#/rooms/" + code)
	voter.waitForText("room-code", code)
	return ui, voter, code
}

func postOverHTTP(t *testing.T, ui *uiServer, code, text string) {
	t.Helper()
	response, err := http.Post(ui.url+"/api/rooms/"+code+"/questions", "application/json", strings.NewReader(questionBody(text)))
	if err != nil {
		t.Fatalf("posting %q: %v", text, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("posting %q: status = %d", text, response.StatusCode)
	}
}

func (p *page) expectVote(t *testing.T, text string, pressed bool, label string) {
	t.Helper()
	p.waitUntil("the vote button says "+label, fmt.Sprintf(
		`(() => { const b = document.querySelector(%q); return !b.disabled && b.getAttribute("aria-label") === %q })()`,
		p.onQuestion(text, "vote-button"), label))
	if p.votePressed(text) != pressed {
		t.Errorf("pressed = %t, want %t", !pressed, pressed)
	}
}

func TestUI_Vote_UpvoteAndTakeBack_ShowStateCountAndName(t *testing.T) {
	_, voter, _ := voterInUI(t, "Why Go?")
	voter.expectVote(t, "Why Go?", false, "Upvote, 0 votes")

	voter.clickVote("Why Go?")
	voter.expectVote(t, "Why Go?", true, "Upvote, 1 vote")
	voter.reload()
	voter.expectVote(t, "Why Go?", true, "Upvote, 1 vote")
	voter.clickVote("Why Go?")

	voter.expectVote(t, "Why Go?", false, "Upvote, 0 votes")
}

func TestUI_Vote_Presenter_CanVote(t *testing.T) {
	presenter, code := openRoomInUI(startUI(t))
	presenter.text("presenter-notice")
	postOverHTTP(t, presenter.ui, code, "Mine?")
	presenter.reload()

	presenter.clickVote("Mine?")

	presenter.expectVote(t, "Mine?", true, "Upvote, 1 vote")
}

func TestUI_Vote_Reorder_FollowsTheServerAndKeepsTheFocus(t *testing.T) {
	_, voter, _ := voterInUI(t, "Older?", "Newer?")

	voter.clickVote("Newer?")

	voter.expectVote(t, "Newer?", true, "Upvote, 1 vote")
	if got, want := voter.texts("question-text"), []string{"Newer?", "Older?"}; !slices.Equal(got, want) {
		t.Errorf("order = %q, want %q", got, want)
	}
	focused := voter.read(`document.activeElement.closest('[data-testid="question"]')?.querySelector('[data-testid="question-text"]').textContent ?? ""`)
	if focused != "Newer?" || voter.focusedTestID() != "vote-button" {
		t.Errorf("focus is on %q of %q, want the vote button of Newer?", voter.focusedTestID(), focused)
	}
}

func TestUI_Vote_TappedTwiceWhilePending_SendsOneRequest(t *testing.T) {
	_, voter, code := voterInUI(t, "Why Go?")
	withoutLiveUpdates(voter, code)
	voter.evaluate(countRequests)
	voter.evaluate(slowLoads)

	voter.clickVote("Why Go?")
	voter.clickVote("Why Go?")

	voter.expectVote(t, "Why Go?", true, "Upvote, 1 vote")
	if got := voter.read(`String(window.sent.PUT) + " " + String(window.sent.DELETE ?? 0)`); got != "1 0" {
		t.Errorf("PUT and DELETE sent = %s, want 1 0", got)
	}
}

func TestUI_Vote_OlderLoadArrivesFirst_BothButtonsWaitForTheLatest(t *testing.T) {
	_, voter, code := voterInUI(t, "Older?", "Newer?")
	withoutLiveUpdates(voter, code)
	voter.evaluate(slowLoads)
	voter.clickVote("Older?")
	voter.clickVote("Newer?")

	voter.waitUntil("the older load has arrived", `window.delivered === 1`)

	for _, text := range []string{"Older?", "Newer?"} {
		if got := voter.voteButton(text, "disabled"); got != "true" {
			t.Errorf("%s: disabled = %s before the latest load arrived", text, got)
		}
	}
	voter.expectVote(t, "Older?", true, "Upvote, 1 vote")
	voter.expectVote(t, "Newer?", true, "Upvote, 1 vote")
}

func TestUI_Vote_Refused_ShowsTheMessageReloadsAndEnables(t *testing.T) {
	_, voter, _ := voterInUI(t, "Why Go?")
	voter.evaluate(refuseVotes)

	voter.clickVote("Why Go?")

	voter.waitUntil("the room is loaded again", `window.loads === 1`)
	voter.waitForText("error", "The question is answered")
	voter.expectVote(t, "Why Go?", false, "Upvote, 0 votes")
}

func TestUI_Vote_NetworkAndReloadFail_ReloadRoomUnblocksTheButton(t *testing.T) {
	_, voter, code := voterInUI(t, "Why Go?")
	withoutLiveUpdates(voter, code)
	voter.evaluate(fmt.Sprintf(failRequestsTo, 2, "/api/rooms/"))
	voter.clickVote("Why Go?")
	voter.text("reload-room-button")
	if got := voter.voteButton("Why Go?", "disabled"); got != "true" {
		t.Fatalf("disabled = %s while the room could not be reloaded", got)
	}

	voter.click("reload-room-button")

	voter.expectVote(t, "Why Go?", false, "Upvote, 0 votes")
	if voter.isVisible("reload-room-button") || voter.isVisible("error") {
		t.Error("Reload room or the error stays after a successful reload")
	}
}

func TestUI_Vote_AnotherRoom_StartsWithItsOwnButtons(t *testing.T) {
	ui, voter, _ := voterInUI(t, "In the first room?")
	voter.clickVote("In the first room?")
	voter.expectVote(t, "In the first room?", true, "Upvote, 1 vote")
	other := openRoomOverHTTP(t, ui)
	postOverHTTP(t, ui, other, "In the second room?")

	voter.open("/#/rooms/" + other)

	voter.expectVote(t, "In the second room?", false, "Upvote, 0 votes")
	if got := voter.texts("question-text"); !slices.Equal(got, []string{"In the second room?"}) {
		t.Errorf("questions = %q", got)
	}
}
