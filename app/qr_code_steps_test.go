package main

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/cucumber/godog"
)

// scannedAddress is what the scenario decoded from the QR code and opened.
type scannedAddress struct{ text string }

var scannedAddresses = perScenario[scannedAddress]{}

func scannedFor(sc *godog.ScenarioContext) *scannedAddress {
	return scannedAddresses.of(sc, func() *scannedAddress { return &scannedAddress{} })
}

func checkShownRoomCode(ctx context.Context, browser *scenarioBrowser, current *roomScenario) error {
	presenter := browser.visitor(ctx, presenterVisitor)
	code := current.knownCode(ctx, browser)
	if header, panel := presenter.text("room-code"), presenter.text("qr-room-code"); header != code || panel != code {
		return fmt.Errorf("the page shows the codes %q and %q, want %q", header, panel, code)
	}
	if address := presenter.location(); !strings.HasSuffix(address, roomAddressSuffix(code)) {
		return fmt.Errorf("the page with the code %q is at %q", code, address)
	}
	return nil
}

func checkQRCodeAddress(ctx context.Context, browser *scenarioBrowser, current *roomScenario) error {
	code := current.knownCode(ctx, browser)
	decoded, err := browser.visitor(ctx, presenterVisitor).scanQRCode()
	if err != nil {
		return err
	}
	if want := browser.ui.url + roomAddressSuffix(code); decoded != want || !strings.Contains(decoded, code) {
		return fmt.Errorf("the QR code holds %q, want %q", decoded, want)
	}
	return nil
}

func checkNoPresenterRights(ctx context.Context, browser *scenarioBrowser, current *roomScenario, scanned *scannedAddress) error {
	key := browser.visitor(ctx, presenterVisitor).stored("presenterKey:" + current.knownCode(ctx, browser))
	if key == "" {
		return errors.New("the presenter's browser holds no key to look for")
	}
	participant := browser.visitor(ctx, participantVisitor)
	participant.waitForText("room-code", current.code)
	stored := participant.read(`JSON.stringify(Object.entries(localStorage))`)
	if strings.Contains(stored, key) || strings.Contains(scanned.text, key) {
		return errors.New("the participant has the room key")
	}
	for _, presenterOnly := range []string{"presenter-notice", "qr-panel", "close-button"} {
		if participant.isVisible(presenterOnly) {
			return fmt.Errorf("the participant sees %s", presenterOnly)
		}
	}
	return nil
}

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		current, browser, scanned := roomFor(sc), browserFor(sc), scannedFor(sc)
		registerShownQRCodeSteps(sc, current, browser)
		registerScanningSteps(sc, current, browser, scanned)
	})
}

func registerShownQRCodeSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser) {
	sc.Step(`^the presenter's page shows the room code$`, func(ctx context.Context) error {
		return checkShownRoomCode(ctx, browser, current)
	})
	sc.Step(`^decoding the QR code image on that page gives the address of that room, which contains the room code$`, func(ctx context.Context) error {
		return checkQRCodeAddress(ctx, browser, current)
	})
}

func registerScanningSteps(sc *godog.ScenarioContext, current *roomScenario, browser *scenarioBrowser, scanned *scannedAddress) {
	sc.Step(`^a participant opens the address decoded from the room's QR code image$`, func(ctx context.Context) error {
		decoded, err := browser.visitor(ctx, presenterVisitor).scanQRCode()
		if err != nil {
			return err
		}
		current.knownCode(ctx, browser)
		scanned.text = decoded
		browser.visitor(ctx, participantVisitor).openAddress(decoded)
		return nil
	})
	sc.Step(`^the participant did not have to type the room code$`, func(ctx context.Context) error {
		participant := browser.visitor(ctx, participantVisitor)
		participant.waitForText("room-code", current.code)
		if address := participant.location(); address != scanned.text {
			return fmt.Errorf("the participant is at %q, not at the scanned %q", address, scanned.text)
		}
		if slices.Contains(participant.visibleFields(), "code-input") {
			return errors.New("the page asks for the room code")
		}
		return nil
	})
	sc.Step(`^the participant does not have the room key$`, func(ctx context.Context) error {
		return checkNoPresenterRights(ctx, browser, current, scanned)
	})
}
