package main

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/cucumber/godog"
)

// smallCap stands for both caps in the scenarios: it replaces 100 rooms and 500
// questions, so that the steps need not create that many. A Go test checks the
// real numbers.
const smallCap = 3

// openOrRefused is true once the page shows what became of opening a room.
const openOrRefused = `(() => { const shown = id => document.querySelector('[data-testid="' + id + '"]').checkVisibility(); return shown("room-code") || shown("error") })()`

// limitsScenario is what a scenario's server held before something was refused.
type limitsScenario struct {
	codes      []string
	closedCode string
	questions  []string
}

var limitsScenarios = perScenario[limitsScenario]{}

func limitsFor(sc *godog.ScenarioContext) *limitsScenario {
	return limitsScenarios.of(sc, func() *limitsScenario { return &limitsScenario{} })
}

// withSmallCaps lowers the caps of the scenario's server and returns its rooms.
func (c *clockedScenario) withSmallCaps() *roomStore {
	rooms := c.app.rooms.Load()
	rooms.mu.Lock()
	defer rooms.mu.Unlock()
	rooms.maxRooms, rooms.maxQuestions = smallCap, smallCap
	return rooms
}

func (l *limitsScenario) openRooms(rooms *roomStore, count int) ([]room, error) {
	opened := make([]room, count)
	for i := range opened {
		each, err := rooms.openWithinCap()
		if err != nil {
			return nil, fmt.Errorf("opening room %d: %w", i+1, err)
		}
		opened[i] = each
		l.codes = append(l.codes, each.code)
	}
	return opened, nil
}

// checkSameRooms compares what the server keeps with what it held before.
func (l *limitsScenario) checkSameRooms(rooms *roomStore) error {
	rooms.mu.Lock()
	defer rooms.mu.Unlock()
	var codes, closed []string
	for code, stored := range rooms.rooms {
		codes = append(codes, code)
		if stored.closed {
			closed = append(closed, code)
		}
	}
	slices.Sort(codes)
	want := slices.Sorted(slices.Values(l.codes))
	if !slices.Equal(codes, want) || !slices.Equal(closed, []string{l.closedCode}) {
		return fmt.Errorf("the server keeps %q with %q closed, want %q with %q closed", codes, closed, want, l.closedCode)
	}
	return nil
}

func checkRefusal(view *page, message string) error {
	if shown := view.text("error"); shown != message {
		return fmt.Errorf("the page says %q, want %q", shown, message)
	}
	return nil
}

func init() {
	// These scenarios need the clocked app too; see needsMovableClock.
	movableClockFeatures = append(movableClockFeatures, "13-limits.feature")
	registerSteps(func(sc *godog.ScenarioContext) {
		current, clocked, browser, limits := roomFor(sc), clockedFor(sc), browserFor(sc), limitsFor(sc)
		registerFullServerSteps(sc, clocked, browser, limits)
		registerFullRoomSteps(sc, current, clocked, browser, limits)
	})
}

// A Given that opens rooms itself first asks for a page, so that without a
// browser the scenario ends as other browser scenarios do.
func registerFullServerSteps(sc *godog.ScenarioContext, clocked *clockedScenario, browser *scenarioBrowser, limits *limitsScenario) {
	sc.Step(`^a server with 100 open rooms, one of which is closed$`, func(ctx context.Context) error {
		browser.visitor(ctx, presenterVisitor)
		rooms := clocked.withSmallCaps()
		opened, err := limits.openRooms(rooms, smallCap)
		if err != nil {
			return err
		}
		limits.closedCode = opened[0].code
		return rooms.closeRoom(opened[0].code, opened[0].presenterKey)
	})
	sc.Step(`^a server with a room opened on day 0 and 99 rooms opened on day 1$`, func(ctx context.Context) error {
		browser.visitor(ctx, presenterVisitor)
		rooms := clocked.withSmallCaps()
		if _, err := limits.openRooms(rooms, 1); err != nil {
			return err
		}
		clocked.app.clock.setAge(24 * time.Hour)
		_, err := limits.openRooms(rooms, smallCap-1)
		return err
	})
	sc.Step(`^(\d+) days have passed since day 0$`, clocked.daysSinceOpening)
	sc.Step(`^a presenter opens one more room$`, func(ctx context.Context) {
		openRoomAsPresenter(ctx, browser).waitUntil("opening succeeds or is refused", openOrRefused)
	})
	sc.Step(`^the presenter is refused with a message that no more rooms can be opened$`, func(ctx context.Context) error {
		presenter := browser.visitor(ctx, presenterVisitor)
		if !presenter.isVisible("open-room-button") {
			return fmt.Errorf("the presenter left the home screen")
		}
		return checkRefusal(presenter, serverFullMessage)
	})
	sc.Step(`^the server still has the same 100 rooms$`, func() error {
		return limits.checkSameRooms(clocked.app.rooms.Load())
	})
}

func registerFullRoomSteps(sc *godog.ScenarioContext, current *roomScenario, clocked *clockedScenario, browser *scenarioBrowser, limits *limitsScenario) {
	sc.Step(`^a room with 500 questions$`, func(ctx context.Context) error {
		clocked.withSmallCaps()
		for i := range smallCap {
			limits.questions = append(limits.questions, fmt.Sprintf("Question %d?", i+1))
		}
		return openRoomWithQuestions(ctx, browser, current, limits.questions)
	})
	sc.Step(`^a participant posts the question "([^"]*)"$`, func(ctx context.Context, text string) {
		current.join(ctx, browser, participantVisitor)
		postQuestion(ctx, browser, participantVisitor, text)
	})
	sc.Step(`^the participant is refused with a message that the room takes no more questions$`, func(ctx context.Context) error {
		return checkRefusal(browser.visitor(ctx, participantVisitor), roomFullMessage)
	})
	sc.Step(`^the room still has the same 500 questions$`, func(ctx context.Context) error {
		view := current.freshView(ctx, browser)
		view.questionID(limits.questions[0])
		if shown := view.texts("question-text"); !slices.Equal(shown, limits.questions) {
			return fmt.Errorf("the room shows %q, want %q", shown, limits.questions)
		}
		return nil
	})
}
