package main

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/cucumber/godog"
)

const (
	presenterVisitor        = "the presenter"
	participantVisitor      = "the participant"
	maxRoomsToFindALetter   = 20
	roomDoesNotExistMessage = "This room does not exist"
)

// roomScenario is the room a scenario talks about as "that room".
type roomScenario struct {
	code         string
	fieldsOnHome []string
	observers    int
}

var roomScenarios = perScenario[roomScenario]{}

func roomFor(sc *godog.ScenarioContext) *roomScenario {
	return roomScenarios.of(sc, func() *roomScenario { return &roomScenario{} })
}

func roomAddressSuffix(code string) string { return "/#/rooms/" + code }

func openRoomAsPresenter(ctx context.Context, browser *scenarioBrowser) *page {
	presenter := browser.visitor(ctx, presenterVisitor)
	presenter.open("/")
	presenter.click("open-room-button")
	return presenter
}

// knownCode is the code of "that room". After a step that only opened the room
// it is read from the presenter's page.
func (r *roomScenario) knownCode(ctx context.Context, browser *scenarioBrowser) string {
	if r.code == "" {
		r.code = browser.visitor(ctx, presenterVisitor).text("room-code")
	}
	return r.code
}

// newObserver is a device that has not seen the room yet.
func (r *roomScenario) newObserver(ctx context.Context, browser *scenarioBrowser) *page {
	r.observers++
	return browser.visitor(ctx, fmt.Sprintf("observer %d", r.observers))
}

func (r *roomScenario) typeCode(ctx context.Context, browser *scenarioBrowser, code string) {
	participant := browser.visitor(ctx, participantVisitor)
	participant.open("/")
	participant.waitForText("service-status", "ok")
	r.fieldsOnHome = participant.visibleFields()
	participant.fill("code-input", code)
	participant.click("join-button")
}

func (r *roomScenario) typeCodeOfThatRoom(ctx context.Context, browser *scenarioBrowser, written func(string) string) error {
	if r.code == "" {
		return errors.New("no step has opened a room")
	}
	r.typeCode(ctx, browser, written(r.code))
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		registerOpenRoomSteps(sc, roomFor(sc), browserFor(sc))
		registerJoinRoomSteps(sc, roomFor(sc), browserFor(sc))
	})
}

func registerOpenRoomSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^a presenter opens a room$`, func(ctx context.Context) {
		openRoomAsPresenter(ctx, browser)
	})
	sc.Step(`^a presenter has opened a room$`, func(ctx context.Context) {
		current.code = openRoomAsPresenter(ctx, browser).text("room-code")
	})
	sc.Step(`^a presenter has opened a room whose code contains a letter$`, func(ctx context.Context) error {
		for range maxRoomsToFindALetter {
			current.code = openRoomAsPresenter(ctx, browser).text("room-code")
			if strings.IndexFunc(current.code, unicode.IsLetter) >= 0 {
				return nil
			}
		}
		return fmt.Errorf("none of %d room codes had a letter", maxRoomsToFindALetter)
	})
	sc.Step(`^the presenter sees the room code of that room$`, func(ctx context.Context) error {
		presenter := browser.visitor(ctx, presenterVisitor)
		shown := presenter.text("room-code")
		if address := presenter.location(); !strings.HasSuffix(address, roomAddressSuffix(shown)) {
			return fmt.Errorf("the page shows the code %q at the address %q", shown, address)
		}
		observer := current.newObserver(ctx, browser)
		observer.open(roomAddressSuffix(shown))
		observer.waitForText("room-code", current.knownCode(ctx, browser))
		return nil
	})
	sc.Step(`^the room code is (\d+) characters long and contains only letters and digits$`, func(ctx context.Context, length int) error {
		code := current.knownCode(ctx, browser)
		if !regexp.MustCompile(fmt.Sprintf(`^[A-Za-z0-9]{%d}$`, length)).MatchString(code) {
			return fmt.Errorf("room code = %q", code)
		}
		return nil
	})
	sc.Step(`^the room has no questions$`, func(ctx context.Context) error {
		observer := current.newObserver(ctx, browser)
		observer.open(roomAddressSuffix(current.knownCode(ctx, browser)))
		observer.text("empty-state")
		if questions := observer.texts("question"); len(questions) > 0 {
			return fmt.Errorf("the room shows the questions %q", questions)
		}
		return nil
	})
}

func registerJoinRoomSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^a participant types the room code of that room$`, func(ctx context.Context) error {
		return current.typeCodeOfThatRoom(ctx, browser, func(code string) string { return code })
	})
	sc.Step(`^a participant types the room code of that room in lowercase$`, func(ctx context.Context) error {
		return current.typeCodeOfThatRoom(ctx, browser, strings.ToLower)
	})
	sc.Step(`^a participant types the room code "([^"]*)"$`, func(ctx context.Context, code string) {
		current.typeCode(ctx, browser, code)
	})
	sc.Step(`^the participant is in that room$`, func(ctx context.Context) error {
		participant := browser.visitor(ctx, participantVisitor)
		participant.waitForText("room-code", current.code)
		if address := participant.location(); !strings.HasSuffix(address, roomAddressSuffix(current.code)) {
			return fmt.Errorf("the participant is at %q", address)
		}
		return nil
	})
	sc.Step(`^the participant was not asked for an account, a name or an e-mail address$`, func(ctx context.Context) error {
		participant := browser.visitor(ctx, participantVisitor)
		participant.text("room-code")
		if !slices.Equal(current.fieldsOnHome, []string{"code-input"}) {
			return fmt.Errorf("before joining, the page asked for %q", current.fieldsOnHome)
		}
		for _, field := range participant.visibleFields() {
			if field != "question-input" {
				return fmt.Errorf("in the room, the page asks for %q", field)
			}
		}
		return nil
	})
	sc.Step(`^no room has been opened$`, func(ctx context.Context) error {
		if current.code != "" {
			return fmt.Errorf("the room %q has been opened", current.code)
		}
		browser.visitor(ctx, participantVisitor)
		return nil
	})
	sc.Step(`^the participant is told that the room does not exist$`, func(ctx context.Context) error {
		told := browser.visitor(ctx, participantVisitor).text("room-not-found")
		if !strings.Contains(told, roomDoesNotExistMessage) {
			return fmt.Errorf("the participant is told %q", told)
		}
		return nil
	})
	sc.Step(`^the participant is not in any room$`, func(ctx context.Context) error {
		participant := browser.visitor(ctx, participantVisitor)
		participant.text("room-not-found")
		for _, partOfARoom := range []string{"room-code", "empty-state", "presenter-notice"} {
			if participant.isVisible(partOfARoom) {
				return fmt.Errorf("the page shows %s", partOfARoom)
			}
		}
		return nil
	})
}
