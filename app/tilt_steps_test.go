package main

import (
	"context"
	"fmt"
	"time"

	"github.com/cucumber/godog"
)

// askedQuestion is the text of the nth question a setup step asks, so a
// scenario's own next question ("Question number 67") continues the series.
func askedQuestion(n int) string { return fmt.Sprintf("Question number %d", n) }

func createRoomWithQuestions(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom, count int) error {
	if err := createRoomOverAPI(ctx, browser, room); err != nil {
		return err
	}
	for n := 1; n <= count; n++ {
		if err := askOverAPI(ctx, browser, room, askedQuestion(n)); err != nil {
			return err
		}
	}
	return nil
}

// openRoomWithReducedMotion opens the room in a new tab that prefers reduced
// motion. The tab must exist before it navigates, so it joins here rather than
// through openRoomAs, which joins only for a visitor without a tab.
func openRoomWithReducedMotion(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom, visitor string) {
	browser.visitor(ctx, visitor).emulateReducedMotion()
	joinWithCode(ctx, browser, visitor, room.code)
	page := browser.visitor(ctx, visitor)
	page.waitForText("room-code", room.code)
	page.evaluate(setSameDocumentMark)
}

func seeTiltWithin(ctx context.Context, browser *scenarioBrowser, since time.Time, limit time.Duration, visitors ...string) error {
	for _, visitor := range visitors {
		page := browser.visitor(ctx, visitor)
		page.waitForTilt()
		if took := time.Since(since); took > limit {
			return fmt.Errorf("%s's question list tilted after %s, want within %s", visitor, took.Round(time.Millisecond), limit)
		}
		if !readOnPage[bool](page, checkSameDocumentMark) {
			return fmt.Errorf("%s's page was reloaded before the question list tilted", visitor)
		}
	}
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser, room, clock := browserFor(sc), roomFor(sc), clockFor(sc)

		sc.Step(`^a room with (\d+) questions$`, func(ctx context.Context, count int) error {
			return createRoomWithQuestions(ctx, browser, room, count)
		})
		sc.Step(`^([A-Z][a-z]+) and ([A-Z][a-z]+) have the room open$`, func(ctx context.Context, first, second string) {
			openRoomAs(ctx, browser, room, first)
			openRoomAs(ctx, browser, room, second)
		})
		sc.Step(`^a participant who prefers reduced motion opens the room$`, func(ctx context.Context) {
			openRoomWithReducedMotion(ctx, browser, room, theParticipant)
		})
		sc.Step(`^the question list does not tilt$`, func(ctx context.Context) {
			browser.visitor(ctx, theParticipant).waitForStillList()
		})
		sc.Step(`^within (\d+) seconds? the question list tilts for ([A-Z][a-z]+) and for ([A-Z][a-z]+)$`, func(ctx context.Context, seconds int, first, second string) error {
			return seeTiltWithin(ctx, browser, clock.previousEnded, time.Duration(seconds)*time.Second, first, second)
		})
	})
}
