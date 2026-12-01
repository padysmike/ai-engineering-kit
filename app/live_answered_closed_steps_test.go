package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/cucumber/godog"
)

// closedFormTestID is what replaces the question form of a closed room.
const closedFormTestID = "form-closed"

// roomIsClosed is a matches function for a room as recordRoom notes it.
const roomIsClosed = `room => room.closed`

// answeredShows is a matches function: the question with the text is labelled
// as answered.
func answeredShows(text string) string {
	return fmt.Sprintf(`room => room.questions.some(q => q["question-text"] === %q && !!q["answered-label"])`, text)
}

// bothMatch matches a room that both functions match at the same moment.
func bothMatch(first, second string) string {
	return fmt.Sprintf(`room => (%s)(room) && (%s)(room)`, first, second)
}

// seenAfterThePresenter checks that each watcher saw the presenter's change in
// time. The presenter's own page is one of those who have to see it.
func seenAfterThePresenter(ctx context.Context, browser *scenarioBrowser, matches string, watchers ...string) error {
	actor := browser.visitor(ctx, presenterVisitor)
	for _, name := range watchers {
		if err := showedInTime(actor, browser.visitor(ctx, name), matches); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

func (p *page) offersNoQuestionForm() error {
	p.text(closedFormTestID)
	if p.isVisible("question-input") || p.isVisible("post-button") {
		return errors.New("the page still offers the question form")
	}
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser := roomFor(sc), browserFor(sc)
		registerClosedAndOpenSteps(sc, current, browser)
		registerEveryoneSeesSteps(sc, browser)
	})
}

func registerClosedAndOpenSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^a closed room with the question "([^"]*)" that the presenter and Ben have open$`, func(ctx context.Context, text string) error {
		if err := openRoomWithQuestion(ctx, browser, current, text); err != nil {
			return err
		}
		if err := closeWithStoredKey(ctx, browser, current.code); err != nil {
			return err
		}
		current.joinAndWatch(ctx, browser, benVisitor)
		return nil
	})
	sc.Step(`^Ana and Ben cannot post a question$`, func(ctx context.Context) error {
		for _, name := range []string{anaVisitor, benVisitor} {
			if err := browser.visitor(ctx, name).offersNoQuestionForm(); err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
		}
		return nil
	})
}

func registerEveryoneSeesSteps(sc *godog.ScenarioContext, browser *scenarioBrowser) {
	everyone := []string{presenterVisitor, anaVisitor, benVisitor}
	sc.Step(`^within 1 second the presenter, Ana and Ben see "([^"]*)" shown as answered below "([^"]*)" without reloading the page$`, func(ctx context.Context, text, above string) error {
		return seenAfterThePresenter(ctx, browser, bothMatch(answeredShows(text), questionShows(above, -1, text)), everyone...)
	})
	sc.Step(`^within 1 second the presenter and Ben see "([^"]*)" shown as answered without reloading the page$`, func(ctx context.Context, text string) error {
		return seenAfterThePresenter(ctx, browser, answeredShows(text), presenterVisitor, benVisitor)
	})
	sc.Step(`^within 1 second the presenter, Ana and Ben see that the room is closed without reloading the page$`, func(ctx context.Context) error {
		return seenAfterThePresenter(ctx, browser, roomIsClosed, everyone...)
	})
}
