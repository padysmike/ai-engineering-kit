package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

const (
	// closingSettled is true once the page shows what became of closing.
	closingSettled = `(() => { const find = id => document.querySelector('[data-testid="' + id + '"]'); return !find("closed-notice").hidden || (!find("error").hidden && !find("close-confirm-button").disabled) })()`
)

// attempt is the server's answer to something a scenario tried.
type attempt struct {
	status  int
	message string
}

// attempts holds what the When steps of a scenario tried, for Then steps to
// judge. Steps for actions without a control in the UI record here.
type attempts struct{ made []attempt }

var attemptRecords = perScenario[attempts]{}

func attemptsFor(sc *godog.ScenarioContext) *attempts {
	return attemptRecords.of(sc, func() *attempts { return &attempts{} })
}

// refused checks that exactly count attempts were made and each was refused.
// A status of 0 accepts any client error, an empty message any message.
func (a *attempts) refused(count, status int, message string) error {
	if len(a.made) != count {
		return fmt.Errorf("%d attempts were made, want %d", len(a.made), count)
	}
	for _, each := range a.made {
		isClientError := each.status >= http.StatusBadRequest && each.status < http.StatusInternalServerError
		if !isClientError || (status != 0 && each.status != status) || (message != "" && each.message != message) {
			return fmt.Errorf("the attempt was answered %d %q, want a refusal %d %q", each.status, each.message, status, message)
		}
	}
	return nil
}

// try sends a request to the server the browser uses, so its contract check
// covers it too. An empty key or body is left out.
func (b *scenarioBrowser) try(ctx context.Context, method, path, presenterKey, body string) (attempt, error) {
	if b.ui == nil {
		return attempt{}, errors.New("no step has started the app")
	}
	request, err := http.NewRequestWithContext(ctx, method, b.ui.url+path, strings.NewReader(body))
	if err != nil {
		return attempt{}, err
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	if presenterKey != "" {
		request.Header.Set("Authorization", "Bearer "+presenterKey)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return attempt{}, err
	}
	defer func() { _ = response.Body.Close() }()
	return readAttempt(response)
}

func readAttempt(response *http.Response) (attempt, error) {
	content, err := io.ReadAll(response.Body)
	if err != nil {
		return attempt{}, err
	}
	var refusal errorResponse
	if response.StatusCode >= http.StatusBadRequest {
		err = json.Unmarshal(content, &refusal)
	}
	return attempt{status: response.StatusCode, message: refusal.Message}, err
}

func (b *scenarioBrowser) tryToPost(ctx context.Context, code, text string) (attempt, error) {
	return b.try(ctx, http.MethodPost, "/api/rooms/"+code+"/questions", "", questionBody(text))
}

// openRoomWithQuestion opens a room in the presenter's browser, which so holds
// the presenter key, posts a question and shows it on the presenter's page.
func openRoomWithQuestion(ctx context.Context, browser *scenarioBrowser, current *roomScenario, text string) error {
	presenter := openRoomAsPresenter(ctx, browser)
	current.code = presenter.text("room-code")
	posted, err := browser.tryToPost(ctx, current.code, text)
	if err != nil {
		return err
	}
	if posted.status != http.StatusCreated {
		return fmt.Errorf("posting %q was answered %d %q", text, posted.status, posted.message)
	}
	presenter.reload()
	presenter.waitForText("question-text", text)
	return nil
}

// closeWithStoredKey closes the room with the key in the presenter's browser
// and shows the closed room on the presenter's page.
func closeWithStoredKey(ctx context.Context, browser *scenarioBrowser, code string) error {
	presenter := browser.visitor(ctx, presenterVisitor)
	key := presenter.stored("presenterKey:" + code)
	if key == "" {
		return errors.New("the presenter's browser holds no key for the room")
	}
	closed, err := browser.try(ctx, http.MethodPut, "/api/rooms/"+code+"/closed", key, "")
	if err != nil {
		return err
	}
	if closed.status != http.StatusNoContent {
		return fmt.Errorf("closing was answered %d %q", closed.status, closed.message)
	}
	presenter.reload()
	presenter.text("closed-notice")
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser, tried := roomFor(sc), browserFor(sc), attemptsFor(sc)
		registerClosingSteps(sc, current, browser)
		registerAttemptSteps(sc, current, browser, tried)
		registerClosedRoomSteps(sc, current, browser)
	})
}

func registerClosingSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^a presenter has opened a room with the question "([^"]*)"$`, func(ctx context.Context, text string) error {
		return openRoomWithQuestion(ctx, browser, current, text)
	})
	sc.Step(`^a room with the question "([^"]*)" that the presenter has closed$`, func(ctx context.Context, text string) error {
		if err := openRoomWithQuestion(ctx, browser, current, text); err != nil {
			return err
		}
		return closeWithStoredKey(ctx, browser, current.code)
	})
	sc.Step(`^the presenter closes the room$`, func(ctx context.Context) {
		presenter := browser.visitor(ctx, presenterVisitor)
		presenter.click("close-button")
		presenter.click("close-confirm-button")
		presenter.waitUntil("closing succeeds or is refused", closingSettled)
	})
	sc.Step(`^the room is shown as closed to the presenter$`, func(ctx context.Context) error {
		presenter := browser.visitor(ctx, presenterVisitor)
		if notice := presenter.text("closed-notice"); !strings.Contains(notice, "closed") {
			return fmt.Errorf("the notice says %q", notice)
		}
		if presenter.isVisible("close-button") || presenter.isVisible("close-confirm") {
			return errors.New("the presenter can still close the room")
		}
		return nil
	})
	sc.Step(`^a participant who then loads the room sees that it is closed$`, func(ctx context.Context) error {
		observer := current.newObserver(ctx, browser)
		observer.open(roomAddressSuffix(current.knownCode(ctx, browser)))
		observer.text("closed-notice")
		if observer.isVisible("question-input") {
			return errors.New("the closed room still offers the question form")
		}
		return nil
	})
}

func registerAttemptSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser, tried *attempts) {
	record := func(made attempt, err error) error {
		if err == nil {
			tried.made = append(tried.made, made)
		}
		return err
	}
	sc.Step(`^a participant tries to post the question "([^"]*)"$`, func(ctx context.Context, text string) error {
		return record(browser.tryToPost(ctx, current.code, text))
	})
	sc.Step(`^a participant without the room key tries to close the room$`, func(ctx context.Context) error {
		return record(browser.try(ctx, http.MethodPut, "/api/rooms/"+current.code+"/closed", "", ""))
	})
	sc.Step(`^the attempt is refused$`, func() error {
		return tried.refused(1, 0, "")
	})
	sc.Step(`^the attempt is refused because the room is closed$`, func() error {
		return tried.refused(1, http.StatusConflict, roomClosedMessage)
	})
}

func registerClosedRoomSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^the room does not contain "([^"]*)"$`, func(ctx context.Context, text string) error {
		observer := current.newObserver(ctx, browser)
		observer.open(roomAddressSuffix(current.code))
		observer.waitForText("room-code", current.code)
		if shown := observer.texts("question-text"); slices.Contains(shown, text) {
			return fmt.Errorf("the room shows %q", shown)
		}
		return nil
	})
	sc.Step(`^a new participant types the room code of that room$`, func(ctx context.Context) error {
		return current.typeCodeOfThatRoom(ctx, browser, func(code string) string { return code })
	})
	sc.Step(`^the participant sees the question "([^"]*)"$`, func(ctx context.Context, text string) error {
		participant := browser.visitor(ctx, participantVisitor)
		participant.waitForText("room-code", current.code)
		if shown := participant.texts("question-text"); !slices.Contains(shown, text) {
			return fmt.Errorf("the participant sees the questions %q", shown)
		}
		return nil
	})
	// This Then also acts: only trying shows that the server refuses the post.
	sc.Step(`^the participant cannot post a question$`, func(ctx context.Context) error {
		participant := browser.visitor(ctx, participantVisitor)
		participant.text("form-closed")
		if participant.isVisible("question-input") || participant.isVisible("post-button") {
			return errors.New("the page still offers the question form")
		}
		made, err := browser.tryToPost(ctx, current.code, "Can I?")
		if err != nil {
			return err
		}
		return (&attempts{made: []attempt{made}}).refused(1, http.StatusConflict, roomClosedMessage)
	})
	// This Then also acts: only posting shows that the room still takes questions.
	sc.Step(`^a participant can still post a question$`, func(ctx context.Context) error {
		participant := current.join(ctx, browser, participantVisitor)
		postQuestion(ctx, browser, participantVisitor, "Still open?")
		if status := participant.read(`document.querySelector('[data-testid="post-status"]').textContent`); status != "Question sent" {
			return fmt.Errorf("after posting the page says %q", status)
		}
		return nil
	})
}
