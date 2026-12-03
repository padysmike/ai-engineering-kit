# 0006. Santa Q&A screens, flows and test ids

- Status: proposed
- Date: 2026-12-03

## Context
Santa Q&A (`docs/product.md`) is used on phones 360 pixels wide and on desktops, by up to 67 people per room. The operations are in `api/openapi.yaml` (ADR 0005). The feature files are on branch `ticket-0-santa-spec`. This ADR fixes the screens, their states and the `data-testid` names before the first ticket, so that tickets do not each invent their own. It follows `docs/ui.md`: plain modules, no framework, nothing loaded from another site.

## Decision

### Screens
Two screens in `index.html`. `app.js` routes by hash and shows one at a time.

**1. Start** (`#/`). Seen by anyone who opens the app.
| Shows / does | Test id | Operation |
|---|---|---|
| "Create a room" button | `create-room` | `createRoom` |
| Room code input (label "Room code") | `room-code-input` | — |
| "Join" button, also Enter in the input | `join-room` | `joinRoom` |
| Service status, kept for the approved `home-page.feature` | `service-status` | `getHealth` |
| Error alert | `error` | — |

States: while a request runs, its button is disabled. Refusals shown in `error`: "Room not found" (404) and "This room is full: 67 people are already in it" (409).

**2. Room** (`#/rooms/<roomCode>`). Seen by the host and the participants.
| Shows / does | Test id | Operation |
|---|---|---|
| Room code, large, for the host to show | `room-code` | `getRoom` |
| Number of people | `participant-count` | `getRoom` |
| Question textarea (label "Your question") | `question-input` | — |
| "Ask" button, also Ctrl+Enter / Cmd+Enter | `ask-question` | `askQuestion` |
| Question list container | `question-list` | `getRoom` |
| One question, repeated | `question` | — |
| Its text, repeated | `question-text` | — |
| Its upvote count, repeated | `question-upvotes` | — |
| Its upvote button, repeated | `upvote` | `upvoteQuestion` |
| Empty list message "No questions yet. Ask the first one." | `empty-list` | — |
| Santa figure | `santa` | — |
| Mute / unmute toggle (`aria-pressed`) | `mute` | — |
| Error alert | `error` | — |

States:
- **Loading:** `question-list` shows "Loading questions…" until the first `getRoom` answers.
- **Empty:** `empty-list` is shown when the room has no questions.
- **Refusals** in `error`: "Write a question first", "A question can have at most 280 characters" (400), "You have already upvoted this question" (409), "Join the room first" (401), "Room not found" (404). A successful action clears the alert.
- **Live:** `getRoom` is called once a second while the room screen is open, and the list is redrawn in the server's order. Polling stops when the screen is left.
- **Tilt:** when `getRoom` says `tilting: true`, `question-list` gets `data-tilting="true"` and a CSS rocking animation. Under `prefers-reduced-motion: reduce`, the attribute is still set, but the animation is off. Tests read the computed `animation-name` of `question-list` to tell whether it moves.

### Santa
- An inline SVG in `index.html`, drawn by us, with no image or font from another site. It is hidden until needed.
- After a successful upvote: `santa` gets `data-action="waving"` for 2 seconds.
- After a successful question: `santa` gets `data-action="gesturing"` for 2 seconds and plays a short jingle made with the Web Audio API, so there is no audio file. The ask click is the user gesture that lets the browser play sound.
- When `santa` is hidden, `data-action` is `"none"`.
- Each time it plays sound, the page increments `document.body.dataset.soundsPlayed`. A headless browser cannot hear, so tests read this counter.
- `mute` stores `muted` in `localStorage` (the device), so the choice stays across rooms. When muted, Santa still moves but plays no sound and the counter does not change.

### Flows and memory
- Create: `createRoom`, store the token, go to `#/rooms/<code>`.
- Join: `joinRoom` with the typed code (upper-cased), store the token, go to `#/rooms/<code>`.
- Opening `#/rooms/<code>` without a token for that room in this tab shows the start screen with the code filled in.
- `sessionStorage` key `token:<roomCode>` holds the participant token, so one tab is one participant. `localStorage` key `muted` holds the mute choice. Nothing else is stored.

### Layout
One column below 720 pixels: the ask form on top, the list below, Santa in the bottom-right corner over the content. From 720 pixels up, the list is wider and the ask form sits beside it. Nothing may scroll sideways at 360 pixels. Long words in a question wrap (`overflow-wrap: anywhere`).

### Feature files → screens
| File | Screens | Test ids |
|---|---|---|
| 01-create-and-join-room | Start, Room | create-room, room-code-input, join-room, room-code, participant-count, error |
| 02-ask-question | Room | question-input, ask-question, question-text, question-upvotes, error |
| 03-live-question-list | Room | question, question-text, question-upvotes, empty-list |
| 04-upvote | Room | upvote, question-text, question-upvotes, error |
| 05-room-capacity | Start, Room | join-room, participant-count, error |
| 06-phone-and-desktop | Room | question-input, ask-question, upvote, question-upvotes |
| 07-waving-santa | Room | santa, mute, upvote, ask-question |
| 08-tilting-room | Room | question-list |

### Test helpers the MVP tickets add
`docs/ui.md` has no helper for the window width or for reduced motion. Ticket 06 adds a visitor option for the viewport width, and ticket 08 adds one that emulates `prefers-reduced-motion`. Both go in new test files, without editing approved ones.

## Consequences
- Tests and browser steps share one vocabulary of test ids. Renaming one is a change to this ADR.
- Santa's sound is tested through a counter, not by listening. Whether it sounds good needs a manual check.
- Polling keeps the UI simple; a tab in the background keeps polling until it is closed.

## Rejected alternatives
- **jQuery, as the client asked:** a dependency and a download from another site, or a vendored copy. Plain modules cover the DOM work here; see the stack ADR.
- **One page per room with the token in the URL:** a shared link would hand over the sender's identity and votes.
- **Santa as an animated GIF and an MP3 file:** binary assets to keep and test. SVG and Web Audio are text in the repository and can be changed in review.
