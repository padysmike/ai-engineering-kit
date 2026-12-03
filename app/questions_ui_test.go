package main

import (
	"strings"
	"testing"
)

const questionInputValue = `document.querySelector('[data-testid="question-input"]').value`

// enterNewRoom creates a room in a new tab and waits for its empty list.
func enterNewRoom(t *testing.T, ui *uiServer) *page {
	t.Helper()
	participant, _ := createRoomInUI(t, ui)
	participant.waitForText("empty-list", "No questions yet. Ask the first one.")
	return participant
}

func TestUI_Room_ParticipantAsks_QuestionIsListedWithNoUpvotesAndInputIsCleared(t *testing.T) {
	ui := startUI(t)
	participant := enterNewRoom(t, ui)

	participant.fill("question-input", "  What is the next step after the PoC? ")
	participant.click("ask-question")

	participant.waitForQuestion("What is the next step after the PoC?", 0)
	if got := readOnPage[string](participant, questionInputValue); got != "" {
		t.Errorf("question-input shows %q after the question was sent, want it empty", got)
	}
	if participant.isVisible("empty-list") {
		t.Error("the empty-list message is still shown with a question in the list")
	}
}

func TestUI_Room_ParticipantAsksWithCtrlEnter_QuestionIsListed(t *testing.T) {
	ui := startUI(t)
	participant := enterNewRoom(t, ui)
	participant.fill("question-input", "Sent from the keyboard")

	participant.evaluate(`document.querySelector('[data-testid="question-input"]').dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", ctrlKey: true, bubbles: true }))`)

	participant.waitForQuestion("Sent from the keyboard", 0)
}

func TestUI_Room_QuestionWithMarkup_IsShownAsText(t *testing.T) {
	ui := startUI(t)
	participant := enterNewRoom(t, ui)

	participant.fill("question-input", "<b>bold</b>?")
	participant.click("ask-question")

	participant.waitForQuestion("<b>bold</b>?", 0)
}

func TestUI_Room_QuestionRefusals(t *testing.T) {
	tests := []struct {
		name        string
		text        string
		wantMessage string
	}{
		{"WHEN the question is only spaces THEN the server's message is shown", "   ", "Write a question first"},
		{"WHEN the question has 281 characters THEN the server's message is shown", strings.Repeat("a", 281), "A question can have at most 280 characters"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ui := startUI(t)
			participant := enterNewRoom(t, ui)

			participant.fill("question-input", tc.text)
			participant.click("ask-question")

			participant.waitForText("error", tc.wantMessage)
			if got := readOnPage[string](participant, questionInputValue); got != tc.text {
				t.Errorf("question-input holds %q after the refusal, want the typed text kept", got)
			}
			participant.waitForText("empty-list", "No questions yet. Ask the first one.")
		})
	}
}
