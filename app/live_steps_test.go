package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/cucumber/godog"
)

// sameDocumentMark is set on a visitor's page when the visitor has the room
// open. A reload clears it, so a live update that reloads the page is caught.
const (
	setSameDocumentMark   = `(() => { window.sameDocumentMark = true; return true })()`
	checkSameDocumentMark = `window.sameDocumentMark === true`
)

// stepClock keeps when the scenario's previous step ended, so a "within N
// seconds" step can time what the step before it set off.
type stepClock struct{ previousEnded time.Time }

var stepClocks = perScenario[stepClock]{}

func clockFor(sc *godog.ScenarioContext) *stepClock {
	return stepClocks.of(sc, func() *stepClock {
		clock := &stepClock{}
		sc.StepContext().After(func(ctx context.Context, _ *godog.Step, _ godog.StepResultStatus, err error) (context.Context, error) {
			clock.previousEnded = time.Now()
			return ctx, err
		})
		return clock
	})
}

// openRoomAs shows the room screen in the visitor's tab. A visitor without a
// tab yet joins the room with its code; one who has a tab is already in it.
func openRoomAs(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom, visitor string) {
	if _, inRoom := browser.visitors[visitor]; !inRoom {
		joinWithCode(ctx, browser, visitor, room.code)
	}
	page := browser.visitor(ctx, visitor)
	page.waitForText("room-code", room.code)
	page.evaluate(setSameDocumentMark)
}

// callAPIWithBody is callAPI for operations that take a JSON body.
func callAPIWithBody(ctx context.Context, browser *scenarioBrowser, method, path, token string, body any, wantStatus int, into any) (err error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, method, browser.serverURL(ctx)+path, bytes.NewReader(encoded))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != wantStatus {
		return fmt.Errorf("%s %s: status %d, want %d", method, path, response.StatusCode, wantStatus)
	}
	return json.NewDecoder(response.Body).Decode(into)
}

// askOverAPI adds a question to the room as its creator, for setup steps.
func askOverAPI(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom, text string) error {
	var asked questionResponse
	return callAPIWithBody(ctx, browser, http.MethodPost, "/api/rooms/"+room.code+"/questions", room.hostToken, newQuestionRequest{Text: text}, http.StatusCreated, &asked)
}

func seeWithin(ctx context.Context, browser *scenarioBrowser, since time.Time, limit time.Duration, visitor, text string, upvotes int) error {
	page := browser.visitor(ctx, visitor)
	page.waitForQuestion(text, upvotes)
	if took := time.Since(since); took > limit {
		return fmt.Errorf("%s saw %q with %d upvotes after %s, want within %s", visitor, text, upvotes, took.Round(time.Millisecond), limit)
	}
	if !readOnPage[bool](page, checkSameDocumentMark) {
		return fmt.Errorf("%s's page was reloaded before it showed %q", visitor, text)
	}
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser, room, clock := browserFor(sc), roomFor(sc), clockFor(sc)

		sc.Step(`^([A-Z][a-z]+) and ([A-Z][a-z]+) are in the same room$`, func(ctx context.Context, first, second string) error {
			if err := createRoomOverAPI(ctx, browser, room); err != nil {
				return err
			}
			openRoomAs(ctx, browser, room, first)
			openRoomAs(ctx, browser, room, second)
			return nil
		})
		sc.Step(`^([A-Z][a-z]+) has the room open$`, func(ctx context.Context, visitor string) {
			openRoomAs(ctx, browser, room, visitor)
		})
		sc.Step(`^(?:a|the) participant opens the room$`, func(ctx context.Context) {
			openRoomAs(ctx, browser, room, theParticipant)
		})
		sc.Step(`^a room with the questions "([^"]*)" and "([^"]*)"$`, func(ctx context.Context, first, second string) error {
			if err := createRoomOverAPI(ctx, browser, room); err != nil {
				return err
			}
			if err := askOverAPI(ctx, browser, room, first); err != nil {
				return err
			}
			return askOverAPI(ctx, browser, room, second)
		})
		sc.Step(`^within (\d+) seconds? ([A-Z][a-z]+) sees (?:the question )?"([^"]*)" with (\d+) upvotes?$`, func(ctx context.Context, seconds int, visitor, text string, upvotes int) error {
			return seeWithin(ctx, browser, clock.previousEnded, time.Duration(seconds)*time.Second, visitor, text, upvotes)
		})
		sc.Step(`^the participant sees the questions "([^"]*)" and "([^"]*)"$`, func(ctx context.Context, first, second string) {
			browser.visitor(ctx, theParticipant).waitForQuestionTexts([]string{first, second})
		})
	})
}
