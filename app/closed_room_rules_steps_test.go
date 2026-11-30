package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/cucumber/godog"
)

// tryToUpvoteAsBen sends Ben's upvote as a request, because the vote button of
// a closed room cannot be tapped.
func tryToUpvoteAsBen(ctx context.Context, browser *scenarioBrowser, current *roomScenario, text string) (attempt, error) {
	ben := current.join(ctx, browser, benVisitor)
	path := questionPath(ben, current, text, "vote")
	if ben.votePressed(text) {
		return attempt{}, fmt.Errorf("Ben has already voted for %q", text)
	}
	return ben.requestAsThisBrowser(http.MethodPut, path)
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser, tried := roomFor(sc), browserFor(sc), attemptsFor(sc)
		sc.Step(`^a room with the question "([^"]*)" that Ana has reacted to with `+setEmoji+`$`,
			func(ctx context.Context, text, emoji string) error {
				if err := openRoomWithQuestions(ctx, browser, current, []string{text}); err != nil {
					return err
				}
				return current.joinAndReact(ctx, browser, text, emoji, anaVisitor)
			})
		sc.Step(`^the presenter has closed the room$`, func(ctx context.Context) error {
			return closeWithStoredKey(ctx, browser, current.code)
		})
		sc.Step(`^Ben tries to upvote "([^"]*)"$`, func(ctx context.Context, text string) error {
			made, err := tryToUpvoteAsBen(ctx, browser, current, text)
			if err == nil {
				tried.made = append(tried.made, made)
			}
			return err
		})
		sc.Step(`^both attempts are refused because the room is closed$`, func() error {
			return tried.refused(2, http.StatusConflict, roomClosedMessage)
		})
	})
}
