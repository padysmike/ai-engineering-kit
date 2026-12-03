package main

import (
	"context"
	"fmt"

	"github.com/cucumber/godog"
)

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser, room := browserFor(sc), roomFor(sc)

		sc.Step(`^a participant is in a room on a screen (\d+) pixels wide$`, func(ctx context.Context, width int) error {
			if err := createRoomOverAPI(ctx, browser, room); err != nil {
				return err
			}
			browser.visitor(ctx, theParticipant).setScreenWidth(width)
			joinWithCode(ctx, browser, theParticipant, room.code)
			browser.visitor(ctx, theParticipant).waitForText("room-code", room.code)
			return nil
		})
		sc.Step(`^the participant sees "([^"]*)" with (\d+) upvotes?$`, func(ctx context.Context, text string, upvotes int) {
			browser.visitor(ctx, theParticipant).waitForQuestion(text, upvotes)
		})
		sc.Step(`^the page does not scroll sideways$`, func(ctx context.Context) error {
			scrollWidth, windowWidth := browser.visitor(ctx, theParticipant).pageAndWindowWidths()
			if scrollWidth > windowWidth {
				return fmt.Errorf("the page is %d pixels wide in a window %d pixels wide, so it scrolls sideways", scrollWidth, windowWidth)
			}
			return nil
		})
	})
}
