package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

const (
	anaVisitor = "Ana"
	benVisitor = "Ben"
	// postSettled is true once the page shows what became of a post: sent, or
	// refused with the button usable again.
	postSettled = `(() => { const find = id => document.querySelector('[data-testid="' + id + '"]'); return find("post-status").textContent === "Question sent" || (!find("error").hidden && !find("post-button").disabled) })()`
)

// lastPost is the question a scenario posted last, and by whom.
type lastPost struct{ visitor, text string }

var lastPosts = perScenario[lastPost]{}

func lastPostFor(sc *godog.ScenarioContext) *lastPost {
	return lastPosts.of(sc, func() *lastPost { return &lastPost{} })
}

// join opens the room on the visitor's device and waits until it is shown.
func (r *roomScenario) join(ctx context.Context, browser *scenarioBrowser, visitor string) *page {
	joined := browser.visitor(ctx, visitor)
	joined.open(roomAddressSuffix(r.code))
	joined.waitForText("room-code", r.code)
	return joined
}

// postQuestion submits a text through the form of a visitor who is in the room
// and waits for the outcome, whichever it is.
func postQuestion(ctx context.Context, browser *scenarioBrowser, visitor, text string) {
	author := browser.visitor(ctx, visitor)
	author.paste("question-input", text)
	author.click("post-button")
	author.waitUntil("the post is sent or refused", postSettled)
}

// questionOfLength is a text of exactly length ASCII characters that trimming
// leaves as it is.
func questionOfLength(length int) string {
	text := strings.Repeat("word ", length/5+1)[:length]
	return strings.TrimSuffix(text, " ") + strings.Repeat("?", length-len(strings.TrimSuffix(text, " ")))
}

func openRoomWithParticipants(ctx context.Context, browser *scenarioBrowser, current *roomScenario, names ...string) {
	current.code = openRoomAsPresenter(ctx, browser).text("room-code")
	for _, name := range names {
		current.join(ctx, browser, name)
	}
}

func checkReceivedQuestion(received, text, authorID string) error {
	if strings.Contains(received, authorID) || strings.Contains(received, anaVisitor) {
		return fmt.Errorf("the room as received identifies the author: %s", received)
	}
	var loaded struct {
		Questions []map[string]any `json:"questions"`
	}
	if err := json.Unmarshal([]byte(received), &loaded); err != nil {
		return fmt.Errorf("reading the received room %q: %w", received, err)
	}
	for _, each := range loaded.Questions {
		if each["text"] != text {
			continue
		}
		fields := slices.Sorted(maps.Keys(each))
		if want := []string{"answered", "id", "reactions", "text", "voted", "votes"}; !slices.Equal(fields, want) {
			return fmt.Errorf("the question has the fields %q, want only %q", fields, want)
		}
		return nil
	}
	return fmt.Errorf("the received room %s lacks the question %q", received, text)
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, last, browser := roomFor(sc), lastPostFor(sc), browserFor(sc)
		registerPostingSteps(sc, current, last, browser)
		registerPostedQuestionSteps(sc, current, last, browser)
	})
}

func registerPostingSteps(sc *godog.ScenarioContext, current *roomScenario, last *lastPost, browser *scenarioBrowser) {
	post := func(ctx context.Context, visitor, text string) {
		*last = lastPost{visitor: visitor, text: text}
		postQuestion(ctx, browser, visitor, text)
	}
	sc.Step(`^a room with the participant Ana$`, func(ctx context.Context) {
		openRoomWithParticipants(ctx, browser, current, anaVisitor)
	})
	sc.Step(`^a room with the participants Ana and Ben$`, func(ctx context.Context) {
		openRoomWithParticipants(ctx, browser, current, anaVisitor, benVisitor)
	})
	sc.Step(`^(Ana|Ben) posts the question "([^"]*)"$`, post)
	sc.Step(`^(Ana|Ben) posts a question of (\d+) characters$`, func(ctx context.Context, visitor string, length int) {
		post(ctx, visitor, questionOfLength(length))
	})
	sc.Step(`^Ana is told that a question can have at most (\d+) characters$`, func(ctx context.Context, limit int) error {
		told := browser.visitor(ctx, anaVisitor).text("error")
		if want := fmt.Sprintf("at most %d characters", limit); !strings.Contains(told, want) {
			return fmt.Errorf("Ana is told %q, want it to say %q", told, want)
		}
		return nil
	})
	sc.Step(`^the question is refused$`, func(ctx context.Context) error {
		if last.visitor == "" {
			return errors.New("no step has posted a question")
		}
		author := browser.visitor(ctx, last.visitor)
		if reason := author.text("error"); reason == "" {
			return errors.New("the author is given no reason")
		}
		if status := author.read(`document.querySelector('[data-testid="post-status"]').textContent`); status != "" {
			return fmt.Errorf("the page says %q about a refused question", status)
		}
		return nil
	})
}

func registerPostedQuestionSteps(sc *godog.ScenarioContext, current *roomScenario, last *lastPost, browser *scenarioBrowser) {
	sc.Step(`^Ben loads the room$`, func(ctx context.Context) {
		ben := browser.visitor(ctx, benVisitor)
		ben.reload()
		ben.waitForText("room-code", current.code)
	})
	sc.Step(`^Ben sees the question "([^"]*)"$`, func(ctx context.Context, text string) error {
		if shown := browser.visitor(ctx, benVisitor).texts("question-text"); !slices.Contains(shown, text) {
			return fmt.Errorf("Ben sees the questions %q", shown)
		}
		return nil
	})
	sc.Step(`^what Ben receives about that question does not identify Ana or Ana's browser$`, func(ctx context.Context) error {
		authorID := browser.visitor(ctx, anaVisitor).stored("browserId")
		if authorID == "" {
			return errors.New("Ana's browser has no id to look for")
		}
		received := browser.visitor(ctx, benVisitor).fetchRoomText(current.code)
		return checkReceivedQuestion(received, last.text, authorID)
	})
	sc.Step(`^the room shows that question in full$`, func(ctx context.Context) error {
		observer := current.newObserver(ctx, browser)
		observer.open(roomAddressSuffix(current.code))
		observer.waitForText("room-code", current.code)
		if shown := observer.texts("question-text"); !slices.Equal(shown, []string{last.text}) {
			return fmt.Errorf("the room shows %q, want only %q", shown, last.text)
		}
		return nil
	})
}
