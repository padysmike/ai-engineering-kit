package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/cucumber/godog"
)

// setEmoji matches one emoji of the set. A looser pattern would also match
// other steps, such as the one that counts votes.
const setEmoji = `(👍|❤️|😂|🤔|👏)`

// tapAs taps an emoji on the page of a visitor who is in the room and waits
// until the page has dealt with it, whatever the outcome.
func tapAs(ctx context.Context, browser *scenarioBrowser, visitor, text, emoji string) *page {
	tapping := browser.visitor(ctx, visitor)
	tapping.tapReaction(text, emoji)
	tapping.waitForReactionSettled(text, emoji)
	return tapping
}

// joinAndReact joins each of them, if need be, adds their reaction and fails
// unless their page then shows it.
func (r *roomScenario) joinAndReact(ctx context.Context, browser *scenarioBrowser, text, emoji string, names ...string) error {
	for _, name := range names {
		r.join(ctx, browser, name)
		if !tapAs(ctx, browser, name, text, emoji).reactionPressed(text, emoji) {
			return fmt.Errorf("%s's page does not show the %s on %q", name, emoji, text)
		}
	}
	return nil
}

// checkReactions loads the room on a new device and compares the counts of the
// given emoji with those wanted.
func (r *roomScenario) checkReactions(ctx context.Context, browser *scenarioBrowser, text string, want map[string]int) error {
	view := r.freshView(ctx, browser)
	for emoji, wanted := range want {
		got, err := view.reactionCount(text, emoji)
		if err != nil || got != wanted {
			return fmt.Errorf("%q has %d %s (%v), want %d", text, got, emoji, err, wanted)
		}
	}
	return nil
}

// reactionShows is a matches function for showedInTime: the question shows that
// many of the emoji.
func reactionShows(text, emoji string, count int) string {
	return fmt.Sprintf(`room => room.questions.some(q => q["question-text"] === %q && q[%q] === %q)`,
		text, reactionTestIDs[emoji]+"-count", strconv.Itoa(count))
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser := roomFor(sc), browserFor(sc)
		registerReactionRoomSteps(sc, current, browser)
		registerReactingSteps(sc, current, browser)
		registerReactionResultSteps(sc, current, browser)
		registerRefusedReactionSteps(sc, current, browser, attemptsFor(sc))
	})
}

func registerReactionRoomSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^a room with the question "([^"]*)" that the presenter, Ana and Ben have open$`, func(ctx context.Context, text string) error {
		if err := openRoomWithQuestions(ctx, browser, current, []string{text}); err != nil {
			return err
		}
		current.joinAndWatch(ctx, browser, anaVisitor, benVisitor)
		return nil
	})
	sc.Step(`^a room with the question "([^"]*)" and the participants Ana and Ben$`, func(ctx context.Context, text string) error {
		if err := openRoomWithQuestions(ctx, browser, current, []string{text}); err != nil {
			return err
		}
		current.join(ctx, browser, anaVisitor)
		current.join(ctx, browser, benVisitor)
		return nil
	})
}

func registerReactingSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^Ana and Ben have reacted to "([^"]*)" with `+setEmoji+`$`, func(ctx context.Context, text, emoji string) error {
		return current.joinAndReact(ctx, browser, text, emoji, anaVisitor, benVisitor)
	})
	sc.Step(`^(Ana|Ben) reacts to "([^"]*)" with `+setEmoji+`$`, func(ctx context.Context, name, text, emoji string) {
		tapAs(ctx, browser, name, text, emoji)
	})
	sc.Step(`^Ana taps `+setEmoji+` on "([^"]*)"$`, func(ctx context.Context, emoji, text string) {
		tapAs(ctx, browser, anaVisitor, text, emoji)
	})
}

func registerReactionResultSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^within 1 second the presenter and Ben see (\d+) `+setEmoji+` on "([^"]*)" without reloading the page$`,
		func(ctx context.Context, count int, emoji, text string) error {
			return everyoneSees(ctx, browser, reactionShows(text, emoji, count))
		})
	sc.Step(`^"([^"]*)" has (\d+) `+setEmoji+`$`, func(ctx context.Context, text string, count int, emoji string) error {
		return current.checkReactions(ctx, browser, text, map[string]int{emoji: count})
	})
	sc.Step(`^"([^"]*)" has (\d+) `+setEmoji+` and (\d+) `+setEmoji+`$`,
		func(ctx context.Context, text string, first int, firstEmoji string, second int, secondEmoji string) error {
			return current.checkReactions(ctx, browser, text, map[string]int{firstEmoji: first, secondEmoji: second})
		})
	sc.Step(`^"([^"]*)" has no reactions$`, func(ctx context.Context, text string) error {
		none := map[string]int{}
		for _, emoji := range reactionEmojis {
			none[emoji] = 0
		}
		return current.checkReactions(ctx, browser, text, none)
	})
}

func registerRefusedReactionSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser, tried *attempts) {
	// The page offers only the set, so this request has no control in it.
	sc.Step(`^a participant sends the reaction (\S+) to "([^"]*)"$`, func(ctx context.Context, emoji, text string) error {
		participant := current.join(ctx, browser, participantVisitor)
		path := fmt.Sprintf("/api/rooms/%s/questions/%s/reactions/%s", current.code, participant.questionID(text), url.PathEscape(emoji))
		made, err := participant.requestAsThisBrowser(http.MethodPut, path)
		if err == nil {
			tried.made = append(tried.made, made)
		}
		return err
	})
	sc.Step(`^the reaction is refused$`, func() error {
		return tried.refused(1, http.StatusBadRequest, emojiNotAvailableMessage)
	})
}
