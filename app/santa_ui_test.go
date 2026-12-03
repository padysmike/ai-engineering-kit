package main

import (
	"testing"
)

const (
	santaAnimations = `document.querySelector('[data-testid="santa"]').getAnimations({ subtree: true }).length`
	storedMute      = `localStorage.getItem("muted")`
	santaAtRest     = "hidden, none"
	// countAudioStarts counts the audio contexts the page creates, so a test
	// can see when the page starts Web Audio.
	countAudioStarts = `(() => { window.audioStarts = 0; window.AudioContext = class extends AudioContext { constructor() { super(); window.audioStarts++ } }; return true })()`
	audioStarts      = `window.audioStarts`
)

func TestUI_Room_ParticipantUpvotes_SantaWavesThenRests(t *testing.T) {
	ui := startUI(t)
	_, participant := roomWithQuestionsInUI(t, ui, "Wave for me")

	participant.upvote("Wave for me")

	participant.waitForSanta("waving")
	participant.waitForAttribute("santa", "data-action", "none")
	if got := readOnPage[string](participant, santaState); got != santaAtRest {
		t.Errorf("Santa after his two seconds is %q, want %q", got, santaAtRest)
	}
}

func TestUI_Room_UpvoteRefused_SantaStaysAtRest(t *testing.T) {
	ui := startUI(t)
	_, participant := roomWithQuestionsInUI(t, ui, "Only question")
	participant.upvote("Only question")
	participant.waitForSanta("waving")
	participant.waitForAttribute("santa", "data-action", "none")

	participant.upvote("Only question")

	participant.waitForText("error", alreadyUpvotedMessage)
	if got := readOnPage[string](participant, santaState); got != santaAtRest {
		t.Errorf("Santa after a refused upvote is %q, want %q", got, santaAtRest)
	}
}

func TestUI_Room_EmptyQuestionRefused_SantaStaysAtRestAndSilent(t *testing.T) {
	ui := startUI(t)
	host, _ := createRoomInUI(t, ui)

	host.click("ask-question")

	host.waitForText("error", "Write a question first")
	if got := readOnPage[string](host, santaState); got != santaAtRest {
		t.Errorf("Santa after a refused question is %q, want %q", got, santaAtRest)
	}
	if played := readOnPage[int](host, soundsPlayed); played != 0 {
		t.Errorf("sounds played after a refused question = %d, want 0", played)
	}
}

func TestUI_Room_ParticipantMutesAndReopens_MuteIsKeptOnTheDevice(t *testing.T) {
	ui := startUI(t)
	host, _ := createRoomInUI(t, ui)
	host.click("mute")
	host.waitForAttribute("mute", "aria-pressed", "true")

	host.open("/")

	host.waitForAttribute("mute", "aria-pressed", "true")
	if got := readOnPage[string](host, storedMute); got != "true" {
		t.Errorf("localStorage muted = %q, want \"true\"", got)
	}
}

func TestUI_Room_MutedParticipantAsks_SantaGesturesWithoutSound(t *testing.T) {
	ui := startUI(t)
	host, _ := createRoomInUI(t, ui)
	host.click("mute")
	host.waitForAttribute("mute", "aria-pressed", "true")

	host.fill("question-input", "Quiet please?")
	host.click("ask-question")

	host.waitForSanta("gesturing")
	if played := readOnPage[int](host, soundsPlayed); played != 0 {
		t.Errorf("sounds played while muted = %d, want 0", played)
	}
}

func TestUI_Room_SantaMotion(t *testing.T) {
	tests := []struct {
		name         string
		reduceMotion bool
		moves        bool
	}{
		{"WHEN the device asks for reduced motion THEN Santa waves without moving", true, false},
		{"WHEN the device does not ask for reduced motion THEN Santa's arm moves", false, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ui := startUI(t)
			host, code := createRoomInUI(t, ui)
			host.fill("question-input", "Wave for me")
			host.click("ask-question")
			host.waitForQuestion("Wave for me", 0)
			participant := ui.visitor()
			if tc.reduceMotion {
				participant.preferReducedMotionForSanta()
			}
			participant.open("/")
			participant.fill("room-code-input", code)
			participant.click("join-room")

			participant.upvote("Wave for me")

			participant.waitForSanta("waving")
			if moves := readOnPage[int](participant, santaAnimations) > 0; moves != tc.moves {
				t.Errorf("Santa moves = %t, want %t", moves, tc.moves)
			}
		})
	}
}

func TestUI_Room_SantaWavesOnAPhone_PageDoesNotScrollSideways(t *testing.T) {
	ui := startUI(t)
	host, code := createRoomInUI(t, ui)
	host.fill("question-input", "Wave for me")
	host.click("ask-question")
	host.waitForQuestion("Wave for me", 0)
	participant := ui.visitor()
	participant.setScreenWidth(360)
	participant.open("/")
	participant.fill("room-code-input", code)
	participant.click("join-room")

	participant.upvote("Wave for me")

	participant.waitForSanta("waving")
	if scrollWidth, windowWidth := participant.pageAndWindowWidths(); scrollWidth > windowWidth {
		t.Errorf("with Santa waving the page is %d pixels wide in a %d-pixel window", scrollWidth, windowWidth)
	}
}

// Browsers allow sound only from inside the click, so the page must start
// Web Audio before it waits for the server. A refused question shows that it
// does: the audio is started although the server's answer never allows Santa.
func TestUI_Room_ParticipantClicksAsk_AudioStartsBeforeTheServerAnswers(t *testing.T) {
	ui := startUI(t)
	host, _ := createRoomInUI(t, ui)
	host.evaluate(countAudioStarts)

	host.click("ask-question")

	host.waitForText("error", "Write a question first")
	if started := readOnPage[int](host, audioStarts); started != 1 {
		t.Errorf("audio contexts started by the ask click = %d, want 1", started)
	}
}
