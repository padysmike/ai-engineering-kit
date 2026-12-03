package main

import (
	"fmt"
	"testing"
)

// roomOfManyQuestionsInUI creates a room in the host's tab and asks count
// questions through the API from that tab, so the requests pass the contract check.
func roomOfManyQuestionsInUI(t *testing.T, ui *uiServer, count int) string {
	t.Helper()
	host, code := createRoomInUI(t, ui)
	askManyInUI(host, code, count)
	return code
}

func askManyInUI(host *page, code string, count int) {
	host.evaluate(fmt.Sprintf(`(async () => {
		const token = sessionStorage.getItem("token:%[1]s");
		for (let n = 1; n <= %[2]d; n++) {
			const response = await fetch("/api/rooms/%[1]s/questions", { method: "POST", headers: { "Content-Type": "application/json", Authorization: "Bearer " + token }, body: JSON.stringify({ text: "Question number " + n }) });
			if (response.status !== 201) throw new Error("asking: status " + response.status);
		}
	})()`, code, count))
}

// joinTabInUI joins the room in a tab that already exists, so the tab can be
// set up before it opens the app.
func joinTabInUI(participant *page, code string) {
	participant.open("/")
	participant.fill("room-code-input", code)
	participant.click("join-room")
	participant.waitForText("room-code", code)
}

func TestUI_Room_ThresholdReached_ListTiltsWithTheServersFlag(t *testing.T) {
	ui := startUI(t)
	code := roomOfManyQuestionsInUI(t, ui, tiltAtQuestions)

	participant := joinRoomInUI(t, ui, code)

	participant.waitForTilt()
	if got := participant.listMotion().Tilting; got != "true" {
		t.Errorf("data-tilting = %q, want \"true\"", got)
	}
}

func TestUI_Room_ThresholdReachedWithReducedMotion_ListIsFlaggedButStill(t *testing.T) {
	ui := startUI(t)
	code := roomOfManyQuestionsInUI(t, ui, tiltAtQuestions)
	participant := ui.visitor()
	participant.emulateReducedMotion()

	joinTabInUI(participant, code)

	participant.waitForStillList()
	if got := participant.listMotion().Tilting; got != "true" {
		t.Errorf("data-tilting = %q, want \"true\" with the animation off", got)
	}
}

// The list is as tall as 67 questions, so even a small rotation swings its
// corners far to the sides; the page must not scroll sideways at either end.
func TestUI_TiltingListOnPhone(t *testing.T) {
	tests := []struct {
		name string
		time string
	}{
		{"WHEN the swing is at its start THEN the page does not scroll sideways", "0"},
		{"WHEN the swing is at its end THEN the page does not scroll sideways", "animation.effect.getTiming().duration"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ui := startUI(t)
			host := createRoomOnScreen(ui, phoneWidthPixels)
			askManyInUI(host, host.text("room-code"), tiltAtQuestions)
			host.waitForTilt()

			host.evaluate(fmt.Sprintf(`(() => { const animation = document.querySelector('[data-testid="question-list"]').getAnimations()[0]; animation.pause(); animation.currentTime = %s; return true })()`, tc.time))

			assertNoSidewaysScroll(t, host)
		})
	}
}
