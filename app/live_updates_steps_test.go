package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/cucumber/godog"
)

const (
	firstRoomVisitor  = "the participant in the first room"
	secondRoomVisitor = "the participant in the second room"
	// openRoomScript opens a room from a page and gives its code.
	openRoomScript = `fetch("/api/rooms", { method: "POST" }).then(r => r.json()).then(opened => opened.code)`
)

// watchTogether prepares the pages of people who are all in the room.
func watchTogether(ctx context.Context, browser *scenarioBrowser, visitors ...string) {
	for _, visitor := range visitors {
		browser.visitor(ctx, visitor).watchForChanges()
	}
}

// joinAndWatch joins those who are not the presenter, who is in the room
// already and must not load it again, and prepares every page.
func (r *roomScenario) joinAndWatch(ctx context.Context, browser *scenarioBrowser, names ...string) {
	presenter := browser.visitor(ctx, presenterVisitor)
	for _, name := range names {
		// A page that has just joined shows what the server holds.
		presenter.waitToShowAs(r.join(ctx, browser, name))
	}
	watchTogether(ctx, browser, append([]string{presenterVisitor}, names...)...)
}

// everyoneSees checks that each watcher saw Ana's change in time.
func everyoneSees(ctx context.Context, browser *scenarioBrowser, matches string) error {
	actor := browser.visitor(ctx, anaVisitor)
	for _, name := range []string{presenterVisitor, benVisitor} {
		if err := showedInTime(actor, browser.visitor(ctx, name), matches); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}

// openRoomFor opens a room and joins it on the visitor's device, which is not
// the presenter's. A question posted from outside must then appear by itself,
// which shows that the page's live connection works.
func openRoomFor(ctx context.Context, browser *scenarioBrowser, visitor string) (string, error) {
	joined := browser.visitor(ctx, visitor)
	joined.open("/")
	joined.waitForText("service-status", "ok")
	code := runOnPage(joined, "opening a room", chromedp.Evaluate[string](openRoomScript, chromedp.EvalAwaitPromise))
	room := &roomScenario{code: code}
	room.join(ctx, browser, visitor)
	posted, err := browser.tryToPost(ctx, room.code, "Is "+visitor+" connected?")
	if err != nil {
		return "", err
	}
	if posted.status != http.StatusCreated {
		return "", fmt.Errorf("posting was answered %d %q", posted.status, posted.message)
	}
	joined.waitForText("question-text", "Is "+visitor+" connected?")
	return room.code, nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser := roomFor(sc), browserFor(sc)
		registerOpenAndWatchingSteps(sc, current, browser)
		registerSeenLiveSteps(sc, browser)
		registerSeparateRoomSteps(sc, browser)
	})
}

func registerOpenAndWatchingSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^a room that the presenter and the participants Ana and Ben have open$`, func(ctx context.Context) {
		current.code = openRoomAsPresenter(ctx, browser).text("room-code")
		current.joinAndWatch(ctx, browser, anaVisitor, benVisitor)
	})
	sc.Step(`^the presenter and the participants Ana and Ben have the room open$`, func(ctx context.Context) {
		current.joinAndWatch(ctx, browser, anaVisitor, benVisitor)
	})
	sc.Step(`^a room with the question "([^"]*)" that Ana has upvoted$`, func(ctx context.Context, text string) error {
		if err := openRoomWithQuestions(ctx, browser, current, []string{text}); err != nil {
			return err
		}
		ana := current.join(ctx, browser, anaVisitor)
		ana.clickVote(text)
		ana.waitForVoteSettled(text)
		if !ana.votePressed(text) {
			return fmt.Errorf("Ana's page does not show a vote for %q", text)
		}
		return nil
	})
	sc.Step(`^the presenter and Ben have the room open$`, func(ctx context.Context) {
		browser.visitor(ctx, presenterVisitor).waitToShowAs(current.join(ctx, browser, benVisitor))
		// Ana joined in an earlier step and is the one who acts next.
		watchTogether(ctx, browser, presenterVisitor, anaVisitor, benVisitor)
	})
	sc.Step(`^Ana upvotes "([^"]*)"$`, func(ctx context.Context, text string) {
		ana := browser.visitor(ctx, anaVisitor)
		ana.clickVote(text)
		ana.waitForVoteSettled(text)
	})
}

func registerSeenLiveSteps(sc *godog.ScenarioContext, browser *scenarioBrowser) {
	sc.Step(`^within 1 second the presenter and Ben see "([^"]*)" without reloading the page$`, func(ctx context.Context, text string) error {
		return everyoneSees(ctx, browser, questionShows(text, -1, ""))
	})
	sc.Step(`^within 1 second the presenter and Ben see "([^"]*)" with (\d+) votes? without reloading the page$`, func(ctx context.Context, text string, votes int) error {
		return everyoneSees(ctx, browser, questionShows(text, votes, ""))
	})
	sc.Step(`^within 1 second the presenter and Ben see "([^"]*)" with (\d+) votes?, listed above "([^"]*)", without reloading the page$`, func(ctx context.Context, text, votes, below string) error {
		count, err := strconv.Atoi(votes)
		if err != nil {
			return err
		}
		return everyoneSees(ctx, browser, questionShows(text, count, below))
	})
}

func registerSeparateRoomSteps(sc *godog.ScenarioContext, browser *scenarioBrowser) {
	sc.Step(`^two open rooms, each with a participant who has it open$`, func(ctx context.Context) error {
		first, err := openRoomFor(ctx, browser, firstRoomVisitor)
		if err != nil {
			return err
		}
		second, err := openRoomFor(ctx, browser, secondRoomVisitor)
		if err == nil && first == second {
			return errors.New("both participants are in the same room")
		}
		return err
	})
	sc.Step(`^the participant in the first room posts the question "([^"]*)"$`, func(ctx context.Context, text string) {
		postQuestion(ctx, browser, firstRoomVisitor, text)
	})
	sc.Step(`^(\d+) seconds? passes$`, func(seconds int) {
		time.Sleep(time.Duration(seconds) * time.Second)
	})
	sc.Step(`^the participant in the second room does not see "([^"]*)"$`, func(ctx context.Context, text string) error {
		// Without this, a post that failed would also be unseen.
		first := browser.visitor(ctx, firstRoomVisitor)
		if shown := first.texts("question-text"); !slices.Contains(shown, text) {
			return fmt.Errorf("the first room does not show it either: %q", shown)
		}
		if shown := browser.visitor(ctx, secondRoomVisitor).texts("question-text"); slices.Contains(shown, text) {
			return fmt.Errorf("the second room shows %q", shown)
		}
		return nil
	})
}
