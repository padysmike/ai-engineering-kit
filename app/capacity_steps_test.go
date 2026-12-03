package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/cucumber/godog"
)

// fillRoomOverAPI creates the scenario's room and joins it until it holds
// people, the host included.
func fillRoomOverAPI(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom, people int) error {
	if people < 1 {
		return fmt.Errorf("a room holds at least its host, got %d people", people)
	}
	if err := createRoomOverAPI(ctx, browser, room); err != nil {
		return err
	}
	for joined := 1; joined < people; joined++ {
		var membership membershipResponse
		if err := callAPI(ctx, browser, http.MethodPost, "/api/rooms/"+room.code+"/participants", "", http.StatusCreated, &membership); err != nil {
			return fmt.Errorf("join number %d: %w", joined, err)
		}
	}
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser, room := browserFor(sc), roomFor(sc)

		sc.Step(`^a room with (\d+) people in it$`, func(ctx context.Context, people int) error {
			return fillRoomOverAPI(ctx, browser, room, people)
		})
	})
}
