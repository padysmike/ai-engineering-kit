package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"

	"github.com/cucumber/godog"
)

const (
	theHost        = "the host"
	theParticipant = "the participant"
)

var roomCodeCharacters = regexp.MustCompile(`^[A-Z0-9]*$`)

// scenarioRoom is the room a scenario is about: its code, and the token of a
// member that setup and checks use to read it over the API.
type scenarioRoom struct{ code, hostToken string }

var scenarioRooms = perScenario[scenarioRoom]{}

func roomFor(sc *godog.ScenarioContext) *scenarioRoom {
	return scenarioRooms.of(sc, func() *scenarioRoom { return &scenarioRoom{} })
}

func createRoomAs(ctx context.Context, browser *scenarioBrowser, visitor string) {
	page := browser.visitor(ctx, visitor)
	page.open("/")
	page.click("create-room")
}

func joinWithCode(ctx context.Context, browser *scenarioBrowser, visitor, code string) {
	page := browser.visitor(ctx, visitor)
	page.open("/")
	page.fill("room-code-input", code)
	page.click("join-room")
}

// callAPI sends a setup or check request to the scenario's app and decodes
// the answer, which must have wantStatus.
func callAPI(ctx context.Context, browser *scenarioBrowser, method, path, token string, wantStatus int, into any) (err error) {
	request, err := http.NewRequestWithContext(ctx, method, browser.serverURL(ctx)+path, nil)
	if err != nil {
		return err
	}
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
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

func createRoomOverAPI(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom) error {
	var created membershipResponse
	if err := callAPI(ctx, browser, http.MethodPost, "/api/rooms", "", http.StatusCreated, &created); err != nil {
		return err
	}
	room.code, room.hostToken = created.RoomCode, created.ParticipantToken
	return nil
}

func readRoomOverAPI(ctx context.Context, browser *scenarioBrowser, room *scenarioRoom) (roomResponse, error) {
	var read roomResponse
	if room.hostToken == "" {
		return read, fmt.Errorf("no member token recorded for room %q; create the room with a Given step", room.code)
	}
	return read, callAPI(ctx, browser, http.MethodGet, "/api/rooms/"+room.code, room.hostToken, http.StatusOK, &read)
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser, room := browserFor(sc), roomFor(sc)

		sc.Step(`^the host creates a room$`, func(ctx context.Context) {
			createRoomAs(ctx, browser, theHost)
		})
		sc.Step(`^a host has created a room$`, func(ctx context.Context) error {
			return createRoomOverAPI(ctx, browser, room)
		})
		sc.Step(`^a participant joins the room with its code$`, func(ctx context.Context) {
			joinWithCode(ctx, browser, theParticipant, room.code)
		})
		sc.Step(`^a participant joins the room with the code "([^"]*)"$`, func(ctx context.Context, code string) {
			joinWithCode(ctx, browser, theParticipant, code)
		})
		sc.Step(`^the host is in a new room$`, func(ctx context.Context) error {
			room.code = browser.visitor(ctx, theHost).text("room-code")
			if room.code == "" {
				return fmt.Errorf("the host's room screen shows no room code")
			}
			return nil
		})
		sc.Step(`^the room code has (\d+) characters$`, func(want int) error {
			if len(room.code) != want || !roomCodeCharacters.MatchString(room.code) {
				return fmt.Errorf("room code %q: want %d characters from A-Z and 0-9", room.code, want)
			}
			return nil
		})
		sc.Step(`^the participant is in the room$`, func(ctx context.Context) {
			browser.visitor(ctx, theParticipant).waitForText("room-code", room.code)
		})
		sc.Step(`^the room has (\d+) participants$`, func(ctx context.Context, want int) error {
			read, err := readRoomOverAPI(ctx, browser, room)
			if err != nil {
				return err
			}
			if read.Participants != want {
				return fmt.Errorf("room %s has %d participants, want %d", room.code, read.Participants, want)
			}
			return nil
		})
		sc.Step(`^the participant sees the message "([^"]*)"$`, func(ctx context.Context, want string) {
			browser.visitor(ctx, theParticipant).waitForTextInAny([]string{"error", "empty-list"}, want)
		})
	})
}
