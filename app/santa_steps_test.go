package main

import (
	"context"
	"fmt"

	"github.com/cucumber/godog"
)

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser, room := browserFor(sc), roomFor(sc)

		sc.Step(`^a participant is in a room with the question "([^"]*)"$`, func(ctx context.Context, text string) error {
			if err := roomWithQuestions(ctx, browser, room, text); err != nil {
				return err
			}
			openRoomAs(ctx, browser, room, theParticipant)
			browser.visitor(ctx, theParticipant).waitForQuestion(text, 0)
			return nil
		})
		sc.Step(`^the participant has muted the sound$`, func(ctx context.Context) {
			page := browser.visitor(ctx, theParticipant)
			page.click("mute")
			page.waitForAttribute("mute", "aria-pressed", "true")
		})
		sc.Step(`^the participant sees Santa (waving|gesturing)$`, func(ctx context.Context, action string) {
			browser.visitor(ctx, theParticipant).waitForSanta(action)
		})
		sc.Step(`^the participant's page plays Santa's sound$`, func(ctx context.Context) {
			browser.visitor(ctx, theParticipant).waitForSoundsPlayed(1)
		})
		sc.Step(`^the participant's page plays no sound$`, func(ctx context.Context) error {
			page := browser.visitor(ctx, theParticipant)
			if played := readOnPage[int](page, soundsPlayed); played != 0 {
				return fmt.Errorf("the participant's page played %d sounds, want none", played)
			}
			return nil
		})
	})
}
