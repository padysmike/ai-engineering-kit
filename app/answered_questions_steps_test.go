package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"github.com/cucumber/godog"
)

// otherRoom is the second room of a scenario with two rooms.
type otherRoom struct{ presenterKey string }

var otherRooms = perScenario[otherRoom]{}

func otherRoomFor(sc *godog.ScenarioContext) *otherRoom {
	return otherRooms.of(sc, func() *otherRoom { return &otherRoom{} })
}

// open opens the second room over the API, so no browser holds its key.
func (o *otherRoom) open(ctx context.Context, browser *scenarioBrowser) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, browser.ui.url+"/api/rooms", nil)
	if err != nil {
		return err
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	var opened openedRoomResponse
	if err := json.NewDecoder(response.Body).Decode(&opened); err != nil {
		return fmt.Errorf("opening the second room: %w", err)
	}
	o.presenterKey = opened.PresenterKey
	return nil
}

// answeredShown is true once the page shows the question as answered.
const answeredShown = `(() => { const label = document.querySelector(%q); return !!label && label.checkVisibility() })()`

// markingSettled is true once the page shows what became of marking.
const markingSettled = `(() => { const label = document.querySelector(%q); const confirm = document.querySelector(%q); const shown = id => document.querySelector('[data-testid="' + id + '"]').checkVisibility(); return (!!label && label.checkVisibility()) || shown("reload-room-button") || (shown("error") && !!confirm && !confirm.disabled) })()`

func (p *page) isShownAsAnswered(text string) bool {
	return p.read(fmt.Sprintf("String("+answeredShown+")", p.onQuestion(text, "answered-label"))) == "true"
}

// markAsAnswered marks a question through its controls and confirms.
func (p *page) markAsAnswered(text string) {
	p.clickOnQuestion(text, "answer-button")
	p.clickOnQuestion(text, "answer-confirm-button")
}

// waitForMarkingSettled waits until the page has dealt with a confirmed mark.
func (p *page) waitForMarkingSettled(text string) {
	p.waitUntil("marking "+text+" is settled", fmt.Sprintf(markingSettled,
		p.onQuestion(text, "answered-label"), p.onQuestion(text, "answer-confirm-button")))
}

// tryToMark sends the request that marks a question, with the key given.
func tryToMark(ctx context.Context, browser *scenarioBrowser, current *roomScenario, text, key string) (attempt, error) {
	id := browser.visitor(ctx, presenterVisitor).questionID(text)
	return browser.try(ctx, http.MethodPut, "/api/rooms/"+current.code+"/questions/"+id+"/answered", key, "")
}

// openVotedRoom opens a room with two questions and gives each its votes, and
// then shows the result on the presenter's page.
func openVotedRoom(ctx context.Context, browser *scenarioBrowser, current *roomScenario, texts [2]string, votes [2]int) error {
	if err := openRoomWithQuestions(ctx, browser, current, texts[:]); err != nil {
		return err
	}
	presenter := browser.visitor(ctx, presenterVisitor)
	presenter.reload()
	for i, text := range texts {
		presenter.questionID(text)
		current.upvoteAsNewParticipants(ctx, browser, votes[i], text)
	}
	presenter.reload()
	for i, text := range texts {
		if got, err := presenter.voteCount(text); err != nil || got != votes[i] {
			return fmt.Errorf("%q has %d votes (%v), want %d", text, got, err, votes[i])
		}
	}
	return nil
}

func checkStillOpen(ctx context.Context, browser *scenarioBrowser, current *roomScenario, text string) error {
	view := current.freshView(ctx, browser)
	view.questionID(text)
	if view.isShownAsAnswered(text) {
		return fmt.Errorf("%q is shown as answered", text)
	}
	return nil
}

func checkAbove(view *page, upper, lower string) error {
	shown := view.texts("question-text")
	first, second := slices.Index(shown, upper), slices.Index(shown, lower)
	if first < 0 || second < 0 || first > second {
		return fmt.Errorf("the questions are in the order %q, want %q above %q", shown, upper, lower)
	}
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser := roomFor(sc), browserFor(sc)
		registerAnsweredRoomSteps(sc, current, browser, otherRoomFor(sc))
		registerMarkingSteps(sc, current, browser, attemptsFor(sc), otherRoomFor(sc))
		registerAnsweredResultSteps(sc, current, browser)
	})
}

func registerAnsweredRoomSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser, second *otherRoom) {
	sc.Step(`^a room with the question "([^"]*)" with (\d+) votes? and the question "([^"]*)" with (\d+) votes?$`,
		func(ctx context.Context, first string, firstVotes int, other string, otherVotes int) error {
			return openVotedRoom(ctx, browser, current, [2]string{first, other}, [2]int{firstVotes, otherVotes})
		})
	sc.Step(`^two rooms, and the first one has the question "([^"]*)"$`, func(ctx context.Context, text string) error {
		if err := openRoomWithQuestion(ctx, browser, current, text); err != nil {
			return err
		}
		return second.open(ctx, browser)
	})
	sc.Step(`^the presenter reloads the page$`, func(ctx context.Context) {
		presenter := browser.visitor(ctx, presenterVisitor)
		presenter.reload()
		presenter.waitForText("room-code", current.code)
	})
}

func registerMarkingSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser, tried *attempts, second *otherRoom) {
	record := func(made attempt, err error) error {
		if err == nil {
			tried.made = append(tried.made, made)
		}
		return err
	}
	// It never reloads the presenter's page, so that scenarios about live updates
	// can use it too.
	sc.Step(`^the presenter marks "([^"]*)" as answered$`, func(ctx context.Context, text string) {
		presenter := browser.visitor(ctx, presenterVisitor)
		presenter.markAsAnswered(text)
		presenter.waitForMarkingSettled(text)
	})
	sc.Step(`^a participant without the room key tries to mark "([^"]*)" as answered$`, func(ctx context.Context, text string) error {
		return record(tryToMark(ctx, browser, current, text, ""))
	})
	sc.Step(`^someone with the room key of the second room tries to mark "([^"]*)" as answered$`, func(ctx context.Context, text string) error {
		if second.presenterKey == "" {
			return errors.New("no step has opened a second room")
		}
		return record(tryToMark(ctx, browser, current, text, second.presenterKey))
	})
}

func registerAnsweredResultSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^the room shows "([^"]*)" above "([^"]*)"$`, func(ctx context.Context, upper, lower string) error {
		view := current.freshView(ctx, browser)
		view.questionID(upper)
		return checkAbove(view, upper, lower)
	})
	sc.Step(`^"([^"]*)" is shown as answered$`, func(ctx context.Context, text string) error {
		if !browser.visitor(ctx, presenterVisitor).isShownAsAnswered(text) {
			return fmt.Errorf("the presenter's page does not show %q as answered", text)
		}
		if !current.freshView(ctx, browser).isShownAsAnswered(text) {
			return fmt.Errorf("a newly loaded room does not show %q as answered", text)
		}
		return nil
	})
	sc.Step(`^"([^"]*)" is still open$`, func(ctx context.Context, text string) error {
		return checkStillOpen(ctx, browser, current, text)
	})
}
