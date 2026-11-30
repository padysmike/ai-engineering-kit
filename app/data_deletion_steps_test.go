package main

import (
	"context"
	"fmt"
	"net/http"
	"path"
	"slices"
	"time"

	"github.com/cucumber/godog"
)

// movableClockFeatures are the feature files whose scenarios move the server's
// clock or replace the server.
var movableClockFeatures = []string{"11-data-deletion.feature"}

func needsMovableClock(featurePath string) bool {
	return slices.Contains(movableClockFeatures, path.Base(featurePath))
}

type clockedScenario struct{ app *clockedApp }

var clockedScenarios = perScenario[clockedScenario]{}

func clockedFor(sc *godog.ScenarioContext) *clockedScenario {
	return clockedScenarios.of(sc, func() *clockedScenario { return &clockedScenario{app: newClockedApp()} })
}

// useClockedApp starts the UI before the first step and serves it from the
// clocked app. Without a browser it does nothing, and the first step that needs
// a page skips or fails the scenario as it always does.
func useClockedApp(sc *godog.ScenarioContext, current *clockedScenario, browser *scenarioBrowser) {
	sc.Before(func(ctx context.Context, scenario *godog.Scenario) (context.Context, error) {
		if needsMovableClock(scenario.Uri) && findBrowser() != "" {
			browser.ui = startUIFor(godog.T(ctx))
			browser.ui.serveFrom(current.app)
		}
		return ctx, nil
	})
}

func (c *clockedScenario) daysSinceOpening(days int) {
	c.app.clock.setAge(time.Duration(days) * day)
}

func checkShows(view *page, text string) error {
	view.waitUntil("the room lists "+text, fmt.Sprintf(`Array.from(document.querySelectorAll('[data-testid="question-text"]')).some(e => e.textContent === %q)`, text))
	if view.isVisible("room-not-found") {
		return fmt.Errorf("the page says that the room does not exist")
	}
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, clocked, browser := roomFor(sc), clockedFor(sc), browserFor(sc)
		useClockedApp(sc, clocked, browser)
		registerPassingTimeSteps(sc, current, clocked, browser)
		registerAfterwardsSteps(sc, current, browser)
	})
}

func registerPassingTimeSteps(sc *godog.ScenarioContext, current *roomScenario, clocked *clockedScenario, browser *scenarioBrowser) {
	sc.Step(`^(\d+) days have passed since the room was opened$`, clocked.daysSinceOpening)
	sc.Step(`^a participant posted a question (\d+) days after the room was opened$`, func(ctx context.Context, days int) error {
		clocked.daysSinceOpening(days)
		posted, err := browser.tryToPost(ctx, current.code, "Still active?")
		if err != nil {
			return err
		}
		if posted.status != http.StatusCreated {
			return fmt.Errorf("posting on day %d was answered %d %q", days, posted.status, posted.message)
		}
		return nil
	})
	sc.Step(`^the server restarts$`, clocked.app.restart)
}

func registerAfterwardsSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^the room still exists and the participant sees the question "([^"]*)"$`, func(ctx context.Context, text string) error {
		return checkShows(browser.visitor(ctx, participantVisitor), text)
	})
	sc.Step(`^the participant posts the question "([^"]*)"$`, func(ctx context.Context, text string) {
		postQuestion(ctx, browser, participantVisitor, text)
	})
	sc.Step(`^the room shows the question "([^"]*)"$`, func(ctx context.Context, text string) error {
		return checkShows(current.freshView(ctx, browser), text)
	})
}
