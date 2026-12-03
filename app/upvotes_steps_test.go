package main

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/cucumber/godog"
)

const aParticipant = "a participant"

func roomWithQuestions(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom, texts ...string) error {
	if err := createRoomOverAPI(ctx, browser, room); err != nil {
		return err
	}
	for _, text := range texts {
		if err := askOverAPI(ctx, browser, room, text); err != nil {
			return err
		}
	}
	return nil
}

// upvoteAs clicks upvote in the visitor's tab, which joins the room first if
// the visitor has no tab yet. It does not wait for the answer.
func upvoteAs(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom, visitor, text string) {
	if visitor == aParticipant {
		visitor = theParticipant
	}
	openRoomAs(ctx, browser, room, visitor)
	browser.visitor(ctx, visitor).upvote(text)
}

// roomLists waits until the participant's page lists exactly these
// [text, upvotes] pairs in this order, then checks that the server lists them
// the same way.
func roomLists(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom, want [][]string) error {
	browser.visitor(ctx, theParticipant).waitForQuestionList(want)
	read, err := readRoomOverAPI(ctx, browser, room)
	if err != nil {
		return err
	}
	got := make([][]string, len(read.Questions))
	for i, q := range read.Questions {
		got[i] = []string{q.Text, strconv.Itoa(q.Upvotes)}
	}
	if !slices.EqualFunc(got, want, slices.Equal) {
		return fmt.Errorf("room %s lists %q, want %q", room.code, got, want)
	}
	return nil
}

func listed(text string, upvotes int) []string { return []string{text, strconv.Itoa(upvotes)} }

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser, room := browserFor(sc), roomFor(sc)

		sc.Step(`^a room with the questions "([^"]*)" and "([^"]*)" with 0 upvotes each$`, func(ctx context.Context, first, second string) error {
			return roomWithQuestions(ctx, browser, room, first, second)
		})
		sc.Step(`^a room with the question "([^"]*)"$`, func(ctx context.Context, text string) error {
			return roomWithQuestions(ctx, browser, room, text)
		})
		sc.Step(`^([A-Z][a-z]+) and ([A-Z][a-z]+) are in a room with the question "([^"]*)"$`, func(ctx context.Context, first, second, text string) error {
			if err := roomWithQuestions(ctx, browser, room, text); err != nil {
				return err
			}
			openRoomAs(ctx, browser, room, first)
			openRoomAs(ctx, browser, room, second)
			return nil
		})
		sc.Step(`^a participant has upvoted "([^"]*)"$`, func(ctx context.Context, text string) {
			upvoteAs(ctx, browser, room, theParticipant, text)
			browser.visitor(ctx, theParticipant).waitForQuestion(text, 1)
		})
		sc.Step(`^(a participant|the participant|[A-Z][a-z]+) upvotes "([^"]*)"(?: again)?$`, func(ctx context.Context, visitor, text string) {
			upvoteAs(ctx, browser, room, visitor, text)
		})
		sc.Step(`^the room lists "([^"]*)" with (\d+) upvotes? first and "([^"]*)" with (\d+) upvotes? second$`, func(ctx context.Context, first string, firstUpvotes int, second string, secondUpvotes int) error {
			return roomLists(ctx, browser, room, [][]string{listed(first, firstUpvotes), listed(second, secondUpvotes)})
		})
		sc.Step(`^the room lists "([^"]*)" with (\d+) upvotes?$`, func(ctx context.Context, text string, upvotes int) error {
			return roomLists(ctx, browser, room, [][]string{listed(text, upvotes)})
		})
	})
}
