package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/cucumber/godog"
)

func askAs(ctx context.Context, browser *scenarioBrowser, visitor, text string) {
	page := browser.visitor(ctx, visitor)
	page.fill("question-input", text)
	page.click("ask-question")
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser, room := browserFor(sc), roomFor(sc)

		sc.Step(`^a participant is in a room$`, func(ctx context.Context) error {
			if err := createRoomOverAPI(ctx, browser, room); err != nil {
				return err
			}
			joinWithCode(ctx, browser, theParticipant, room.code)
			browser.visitor(ctx, theParticipant).waitForText("room-code", room.code)
			return nil
		})
		sc.Step(`^(the participant|[A-Z][a-z]+) asks "([^"]*)"$`, func(ctx context.Context, visitor, text string) {
			askAs(ctx, browser, visitor, text)
		})
		sc.Step(`^the participant asks a question of (\d+) characters$`, func(ctx context.Context, length int) {
			askAs(ctx, browser, theParticipant, strings.Repeat("a", length))
		})
		sc.Step(`^the room shows the question "([^"]*)" with (\d+) upvotes?$`, func(ctx context.Context, text string, upvotes int) {
			browser.visitor(ctx, theParticipant).waitForQuestion(text, upvotes)
		})
		sc.Step(`^the room has (\d+) questions?$`, func(ctx context.Context, want int) error {
			read, err := readRoomOverAPI(ctx, browser, room)
			if err != nil {
				return err
			}
			if len(read.Questions) != want {
				return fmt.Errorf("room %s has %d questions, want %d", room.code, len(read.Questions), want)
			}
			return nil
		})
	})
}
