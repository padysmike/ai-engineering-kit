package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/cucumber/godog"
)

// markedAgain is the answer to a request that marks an answered question.
type markedAgain struct{ made attempt }

var markedAgainRecords = perScenario[markedAgain]{}

func markedAgainFor(sc *godog.ScenarioContext) *markedAgain {
	return markedAgainRecords.of(sc, func() *markedAgain { return &markedAgain{} })
}

// reopeningControls counts what in one question could change its answered mark.
const reopeningControls = `String(Array.from(document.querySelector('[data-question-id="%s"]').querySelectorAll("[data-testid]")).filter(e => /^(answer-|reopen|unanswer)/.test(e.dataset.testid)).length)`

// markThroughPresentersPage marks a question without reloading any page.
func markThroughPresentersPage(ctx context.Context, browser *scenarioBrowser, text string) error {
	presenter := browser.visitor(ctx, presenterVisitor)
	presenter.markAsAnswered(text)
	presenter.waitForMarkingSettled(text)
	if !presenter.isShownAsAnswered(text) {
		return fmt.Errorf("the presenter's page does not show %q as answered", text)
	}
	return nil
}

func openAnsweredRoom(ctx context.Context, browser *scenarioBrowser, current *roomScenario, text string, votes int) error {
	if err := openRoomWithQuestion(ctx, browser, current, text); err != nil {
		return err
	}
	current.upvoteAsNewParticipants(ctx, browser, votes, text)
	return markThroughPresentersPage(ctx, browser, text)
}

func openRoomAnaVotedAndReactedIn(ctx context.Context, browser *scenarioBrowser, current *roomScenario, text, emoji string) error {
	if err := openRoomWithQuestion(ctx, browser, current, text); err != nil {
		return err
	}
	ana := current.join(ctx, browser, anaVisitor)
	ana.clickVote(text)
	ana.waitForVoteSettled(text)
	if !ana.votePressed(text) {
		return fmt.Errorf("Ana's page does not show a vote for %q", text)
	}
	return current.joinAndReact(ctx, browser, text, emoji, anaVisitor)
}

// questionPath is the address of one of the things people do to a question.
func questionPath(p *page, current *roomScenario, text, action string) string {
	return fmt.Sprintf("/api/rooms/%s/questions/%s/%s", current.code, p.questionID(text), action)
}

// requestAsAna sends a request from the page Ana already has open.
func requestAsAna(browser *scenarioBrowser, current *roomScenario, method, text, action string) (attempt, error) {
	ana, ok := browser.visitors[anaVisitor]
	if !ok {
		return attempt{}, errors.New("no step has given Ana a page")
	}
	return ana.requestAsThisBrowser(method, questionPath(ana, current, text, action))
}

func tryToUpvoteAsNewParticipant(ctx context.Context, browser *scenarioBrowser, current *roomScenario, text string) (attempt, error) {
	voter := current.newParticipant(ctx, browser)
	voter.questionID(text)
	if voter.votePressed(text) {
		return attempt{}, fmt.Errorf("the new participant has already voted for %q", text)
	}
	return voter.requestAsThisBrowser(http.MethodPut, questionPath(voter, current, text, "vote"))
}

func checkNoWayToReopen(ctx context.Context, browser *scenarioBrowser, text string) error {
	presenter := browser.visitor(ctx, presenterVisitor)
	id := presenter.questionID(text)
	// Only the presenter's view could have such a control.
	if !presenter.isVisible("presenter-notice") || !presenter.isShownAsAnswered(text) {
		return fmt.Errorf("the page is not the presenter's view of the answered %q", text)
	}
	if found := presenter.read(fmt.Sprintf(reopeningControls, id)); found != "0" {
		return fmt.Errorf("%q has %s controls for its answered mark", text, found)
	}
	return nil
}

func checkStillAnswered(ctx context.Context, browser *scenarioBrowser, current *roomScenario, repeated attempt, text string) error {
	if repeated.status != http.StatusNoContent {
		return fmt.Errorf("marking again was answered %d %q, want 204", repeated.status, repeated.message)
	}
	views := map[string]*page{
		"the presenter's page": browser.visitor(ctx, presenterVisitor),
		"a newly loaded room":  current.freshView(ctx, browser),
	}
	for name, view := range views {
		view.questionID(text)
		if !view.isShownAsAnswered(text) {
			return fmt.Errorf("%s does not show %q as answered", name, text)
		}
	}
	return nil
}

func (r *roomScenario) checkVotesAndReactions(ctx context.Context, browser *scenarioBrowser, text string, votes, reactions int, emoji string) error {
	got, err := r.freshView(ctx, browser).voteCount(text)
	if err != nil || got != votes {
		return fmt.Errorf("%q has %d votes (%v), want %d", text, got, err, votes)
	}
	return r.checkReactions(ctx, browser, text, map[string]int{emoji: reactions})
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser, tried := roomFor(sc), browserFor(sc), attemptsFor(sc)
		registerFinalMarkRoomSteps(sc, current, browser)
		registerFrozenAttemptSteps(sc, current, browser, tried)
		registerFrozenResultSteps(sc, current, browser, tried)
		registerReopeningSteps(sc, current, browser, markedAgainFor(sc))
	})
}

func registerFinalMarkRoomSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^a room with the question "([^"]*)" that is marked as answered$`, func(ctx context.Context, text string) error {
		return openAnsweredRoom(ctx, browser, current, text, 0)
	})
	sc.Step(`^a room with the question "([^"]*)" that has (\d+) votes? and is marked as answered$`,
		func(ctx context.Context, text string, votes int) error {
			return openAnsweredRoom(ctx, browser, current, text, votes)
		})
	sc.Step(`^a room with the question "([^"]*)" that Ana has upvoted and reacted to with `+setEmoji+`$`,
		func(ctx context.Context, text, emoji string) error {
			return openRoomAnaVotedAndReactedIn(ctx, browser, current, text, emoji)
		})
	sc.Step(`^the presenter has marked "([^"]*)" as answered$`, func(ctx context.Context, text string) error {
		return markThroughPresentersPage(ctx, browser, text)
	})
}

// These actions have no usable control, so they are sent as requests. They
// assume nothing about why the server refuses them.
func registerFrozenAttemptSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser, tried *attempts) {
	record := func(made attempt, err error) error {
		if err == nil {
			tried.made = append(tried.made, made)
		}
		return err
	}
	sc.Step(`^a participant who has not voted for it tries to upvote "([^"]*)"$`, func(ctx context.Context, text string) error {
		return record(tryToUpvoteAsNewParticipant(ctx, browser, current, text))
	})
	sc.Step(`^a participant tries to react to "([^"]*)" with `+setEmoji+`$`, func(ctx context.Context, text, emoji string) error {
		participant := current.join(ctx, browser, participantVisitor)
		path := questionPath(participant, current, text, "reactions/"+url.PathEscape(emoji))
		return record(participant.requestAsThisBrowser(http.MethodPut, path))
	})
	sc.Step(`^Ana tries to take back the vote for "([^"]*)"$`, func(text string) error {
		return record(requestAsAna(browser, current, http.MethodDelete, text, "vote"))
	})
	sc.Step(`^Ana tries to remove the `+setEmoji+` reaction from "([^"]*)"$`, func(emoji, text string) error {
		return record(requestAsAna(browser, current, http.MethodDelete, text, "reactions/"+url.PathEscape(emoji)))
	})
}

func registerFrozenResultSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser, tried *attempts) {
	sc.Step(`^the attempt is refused because the question is answered$`, func() error {
		return tried.refused(1, http.StatusConflict, questionAnsweredMessage)
	})
	sc.Step(`^both attempts are refused because the question is answered$`, func() error {
		return tried.refused(2, http.StatusConflict, questionAnsweredMessage)
	})
	sc.Step(`^"([^"]*)" has (\d+) votes? and (\d+) `+setEmoji+`$`,
		func(ctx context.Context, text string, votes, reactions int, emoji string) error {
			return current.checkVotesAndReactions(ctx, browser, text, votes, reactions, emoji)
		})
}

func registerReopeningSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser, again *markedAgain) {
	sc.Step(`^the presenter loads the room$`, func(ctx context.Context) {
		presenter := browser.visitor(ctx, presenterVisitor)
		presenter.reload()
		presenter.waitForText("room-code", current.code)
	})
	sc.Step(`^the presenter's page offers no way to mark "([^"]*)" as open again$`, func(ctx context.Context, text string) error {
		return checkNoWayToReopen(ctx, browser, text)
	})
	sc.Step(`^the presenter sends the request that marks "([^"]*)" as answered once more$`, func(ctx context.Context, text string) error {
		key := browser.visitor(ctx, presenterVisitor).stored("presenterKey:" + current.code)
		if key == "" {
			return errors.New("the presenter's browser holds no key for the room")
		}
		made, err := tryToMark(ctx, browser, current, text, key)
		again.made = made
		return err
	})
	sc.Step(`^"([^"]*)" is still shown as answered$`, func(ctx context.Context, text string) error {
		return checkStillAnswered(ctx, browser, current, again.made, text)
	})
}
