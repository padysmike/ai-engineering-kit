package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"

	"github.com/cucumber/godog"
)

// voterVisitor is one tab that stands for many participants in turn. It never
// opens a room, so it never holds a presenter key.
const voterVisitor = "a voter"

var quotedText = regexp.MustCompile(`"([^"]*)"`)

func quotedTexts(list string) []string {
	var texts []string
	for _, match := range quotedText.FindAllStringSubmatch(list, -1) {
		texts = append(texts, match[1])
	}
	return texts
}

// openRoomWithQuestions opens a room in the presenter's browser, which so holds
// the presenter key, and posts the questions in order.
func openRoomWithQuestions(ctx context.Context, browser *scenarioBrowser, current *roomScenario, texts []string) error {
	current.code = openRoomAsPresenter(ctx, browser).text("room-code")
	for _, text := range texts {
		posted, err := browser.tryToPost(ctx, current.code, text)
		if err != nil {
			return err
		}
		if posted.status != http.StatusCreated {
			return fmt.Errorf("posting %q was answered %d %q", text, posted.status, posted.message)
		}
	}
	return nil
}

// newParticipant gives the voter tab a new browser id, as a new device has.
func (r *roomScenario) newParticipant(ctx context.Context, browser *scenarioBrowser) *page {
	voter := r.join(ctx, browser, voterVisitor)
	voter.evaluate(`(() => { localStorage.removeItem("browserId"); return true })()`)
	voter.reload()
	voter.waitForText("room-code", r.code)
	return voter
}

func (r *roomScenario) upvoteAsNewParticipants(ctx context.Context, browser *scenarioBrowser, count int, text string) {
	for range count {
		voter := r.newParticipant(ctx, browser)
		voter.clickVote(text)
		voter.waitForVoteSettled(text)
	}
}

// freshView loads the room on a new device, so it shows what the server holds.
func (r *roomScenario) freshView(ctx context.Context, browser *scenarioBrowser) *page {
	observer := r.newObserver(ctx, browser)
	observer.open(roomAddressSuffix(r.code))
	observer.waitForText("room-code", r.code)
	return observer
}

func checkOrder(view *page, list string) error {
	want := quotedTexts(list)
	if got := view.texts("question-text"); !slices.Equal(got, want) {
		return fmt.Errorf("questions are in the order %q, want %q", got, want)
	}
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser := roomFor(sc), browserFor(sc)
		registerVotingRoomSteps(sc, current, browser)
		registerVotingSteps(sc, current, browser)
		registerVoteResultSteps(sc, current, browser)
	})
}

func registerVotingRoomSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^a room with the question "([^"]*)"$`, func(ctx context.Context, text string) error {
		return openRoomWithQuestion(ctx, browser, current, text)
	})
	sc.Step(`^a room with the questions (".+"), posted in that order$`, func(ctx context.Context, list string) error {
		return openRoomWithQuestions(ctx, browser, current, quotedTexts(list))
	})
}

func registerVotingSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^(\d+) participants? upvotes? "([^"]*)"$`, func(ctx context.Context, count int, text string) {
		current.upvoteAsNewParticipants(ctx, browser, count, text)
	})
	sc.Step(`^another participant upvotes "([^"]*)"$`, func(ctx context.Context, text string) {
		current.upvoteAsNewParticipants(ctx, browser, 1, text)
	})
	sc.Step(`^Ana has upvoted "([^"]*)"$`, func(ctx context.Context, text string) error {
		ana := current.join(ctx, browser, anaVisitor)
		ana.clickVote(text)
		ana.waitForVoteSettled(text)
		if !ana.votePressed(text) {
			return fmt.Errorf("Ana's page does not show a vote for %q", text)
		}
		return nil
	})
	sc.Step(`^Ana reloads the page$`, func(ctx context.Context) {
		ana := browser.visitor(ctx, anaVisitor)
		ana.reload()
		ana.waitForText("room-code", current.code)
	})
	// After a reload Ana's button takes the vote back, so only a request can try
	// to upvote again. A repeated upvote is answered 200 and changes nothing.
	sc.Step(`^Ana tries to upvote "([^"]*)" again$`, func(ctx context.Context, text string) error {
		ana := browser.visitor(ctx, anaVisitor)
		path := fmt.Sprintf("/api/rooms/%s/questions/%s/vote", current.code, ana.questionID(text))
		if status := ana.upvoteAsThisBrowser(path); status != http.StatusOK {
			return fmt.Errorf("upvoting again was answered %d, want 200", status)
		}
		return nil
	})
	sc.Step(`^Ana takes back the vote for "([^"]*)"$`, func(ctx context.Context, text string) error {
		ana := browser.visitor(ctx, anaVisitor)
		if !ana.votePressed(text) {
			return errors.New("Ana's page shows no vote to take back")
		}
		ana.clickVote(text)
		ana.waitForVoteSettled(text)
		return nil
	})
}

func registerVoteResultSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^"([^"]*)" has (\d+) votes?$`, func(ctx context.Context, text string, want int) error {
		got, err := current.freshView(ctx, browser).voteCount(text)
		if err != nil || got != want {
			return fmt.Errorf("%q has %d votes (%v), want %d", text, got, err, want)
		}
		return nil
	})
	sc.Step(`^the presenter, after loading the room, sees the questions in the order (".+")$`, func(ctx context.Context, list string) error {
		presenter := browser.visitor(ctx, presenterVisitor)
		presenter.reload()
		presenter.waitForText("room-code", current.code)
		return checkOrder(presenter, list)
	})
	sc.Step(`^the room shows the questions in the order (".+")$`, func(ctx context.Context, list string) error {
		return checkOrder(current.freshView(ctx, browser), list)
	})
}
