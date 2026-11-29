# 0007. Live Q&A UI: screens, flows and test ids

- Status: proposed
- Date: 2026-11-29

## Context
Several tickets build one small UI. Without a plan, each would invent its own routes, states and
test ids. This plan follows `docs/product.md`, the spec (`ticket-0-qa-spec`, files 01–13), the
API contract (`api/openapi.yaml` and ADR 0006, as of PR #29 at `63277d2`, plus the `PUBLIC_URL`
setting, decided but not in that commit), `docs/ui.md` (plain HTML, CSS and JavaScript modules, no
build step) and a UX review checklist. People use it on a phone during a talk, and the
presenter's page is on a projector.

## Decision

### Routes, roles and storage
| URL | Screen |
|---|---|
| `/#/` (also any unknown route) | Home |
| `/#/rooms/{code}` | Room, as presenter or participant |

- Joining is navigating to the room URL. This is the route the contract leaves to this ADR: the
  QR code holds `{scheme}://{host}/#/rooms/{CODE}`, with the code in upper case and never the key.
- The role is not in the URL. A browser that has a key for the room shows the presenter view;
  any other browser shows the participant view. The server still checks the key on each action.
- `localStorage` holds the browser id (made as ADR 0006 says) and one presenter key per room,
  stored under the code as the server returns it. After loading, the page takes the code from
  `Room.code`, uses it to look up the key and puts it into the URL with `history.replaceState`,
  so a lowercase code works.
- The key never appears on screen, in a URL or in the console. The page sends it only with
  `markQuestionAnswered` and `closeRoom`.
- When `getRoom` answers 404, the page removes that room's key. When a presenter action answers
  401 or 403, it shows the message, removes the key and shows the participant view.
- A draft question is kept in memory only. A reload loses it.

Files: `app.js` (start, routing, storage), `api.js`, `screens/home.js`, `screens/room.js`,
`screens/question.js` and `style.css`.

`api.js` exports one function per `operationId`. `watchRoom` opens the WebSocket there. The QR
function does not fetch: it returns the image URL for the `src` of an `<img>`.

### Home
Seen by everyone. In this order:
- **Join:** a code field with a visible label, with autocorrect, autocapitalisation and
  spellcheck off, and a Join button. Enter submits. The page trims spaces, requires some text
  and URL-encodes it. It accepts any case and leaves validation to the server.
- **Open a room** (`openRoom`), with the notice: "You can present only from this browser on this
  device. Clearing its data or closing a private window loses the presenter controls." On success
  the page stores the key and goes to the room.
- **Service status** (`getHealth`), small and at the bottom. It still shows "ok", which an
  approved scenario checks. "checking" is its loading state, "unavailable" its failure.

States: while `openRoom` runs, its button is disabled and reads "Opening…". A full server (409)
and a network failure show their message in the error element, and the button works again.

### Room, both roles
A header that stays at the top shows the room code. Below it are the notices and the questions
**in the order the server sends them**; the page never sorts. Operations: `getRoom`,
`watchRoom`, `upvoteQuestion`, `takeBackVote`, `reactToQuestion` (`PUT`) and `removeReaction`
(`DELETE`). The last two use `…/questions/{id}/reactions/{emoji}`.

Each question shows, in this order: its text (as text, keeping line breaks), the "Answered"
label if it applies, the vote button with its count, and five reaction buttons in the contract's
order with their counts, also when 0. The vote button calls `takeBackVote` when `voted` is true
and `upvoteQuestion` otherwise. In the same way, a reaction button calls `removeReaction` when
that emoji's `reacted` is true and `reactToQuestion` otherwise. `api.js` URL-encodes the emoji.

| State | What the person sees |
|---|---|
| Loading | "Loading room…" |
| Load failed (network, or a refusal other than 404) | the message and a Retry button |
| Not found (404) | "This room does not exist", then "The code may be wrong, or the room was deleted. Rooms are deleted after 30 days and when the server restarts." and a button to Home that focuses the code field. No questions or room actions |
| Empty, open | participant: "No questions yet. Ask the first one." Presenter: "No questions yet. Share the QR code or the room code." |
| Empty, closed | "No questions were asked in this room." No invitation |
| Closed | a lasting text notice, "This room is closed. You can still read the questions." Counts stay readable; vote and reaction buttons are disabled |
| Answered question | the text label "Answered"; its vote and reaction buttons are disabled; there is no undo control. Muted colours keep a contrast of at least 4.5:1; no opacity |

A disabled button still shows whether this browser had voted or reacted.

### Room, participant
- A question form above the list (`postQuestion`) with a labelled text area. Enter submits,
  Shift+Enter adds a line, and Enter during text composition (IME) does nothing special.
- A counter "n / 280" counts the code points of the trimmed text, as the server does. There is
  no `maxlength`. Over 280 it also says "too long" in words. The button stays enabled, so the
  server refuses, also for an empty question. JavaScript and Go trim a few rare characters
  differently; the server decides.
- Success clears the field, unless the person changed it while the request ran. A refusal or a
  network failure keeps the draft.
- When the room closes, a short explanation replaces the form: "This room is closed, so no more
  questions can be posted." If the field was not empty, the draft stays below it, read-only and
  selectable, as "Your question was not sent:". The same happens if the room disappears.

### Room, presenter
The participant view without the question form; the presenter can still vote and react. It adds:
- The notice "Presenter controls work only in this browser on this device."
- A QR panel with the image (`getRoomQrCode`) and the room code. It is open at first.
  A button in the header hides or shows it, so it is reachable however long the list is. If the
  image fails to load, the panel says so and still shows the code.
- The server builds the QR address from its optional `PUBLIC_URL` setting. Without it, the
  server uses the scheme and host of the request, so a page opened on `localhost` gives a QR code
  that phones cannot use. On `localhost`, `127.0.0.1` or `[::1]` the page therefore warns:
  "Unless the server's PUBLIC_URL is set, phones cannot join with this QR code. Set it, or open
  this page with this computer's network address." The contract does not tell the page whether
  the setting is set, so the condition is part of the text.
- **Mark as answered** (`markQuestionAnswered`) on each open question, also in a closed room.
  It opens a confirmation inside that question: "Mark as answered? This cannot be undone. Its
  votes and reactions will be frozen." Confirm or Cancel.
- **Close room** (`closeRoom`), away from the vote buttons, while the room is open. Its
  confirmation: "Close the room? It cannot be reopened. Nobody can post, vote or react. People
  can still join and read, and you can still mark questions as answered." Confirm or Cancel.

Confirmations are page elements, never `window.confirm`. Only one is open at a time. Opening one
focuses Cancel, and cancelling returns focus to the button that opened it. A live update leaves
it open, unless its action has already happened.

### Actions, errors and refusals
- A button is disabled while its request runs, also if an update redraws it (longer for some,
  see below). If disabling it moved the focus away, the focus returns when it is enabled again.
- There is no optimistic update, and the page shows only the last room it received. While the
  socket is live, it draws nothing from an action's answer. The next socket message shows the
  change, as ADR 0006 requires.
- The socket message may come after the HTTP answer. Until then the shown state is stale, and
  the page chooses a button's call from that state: a second tap meant to undo would only repeat
  the first call. So a vote, reaction, mark or close button stays disabled until the shown room
  has the result of the request. That message may also arrive before the HTTP answer. If it has
  not arrived 2 seconds after a successful answer, the page calls `getRoom`, shows that room and
  enables the button. A failed request enables it at once.
- Without a live socket (also before the live updates ticket), the page calls `getRoom` after
  the action and ignores an answer older than the latest one it asked for.
- The page does not repeat a failed request by itself. The person can tap again safely for
  votes, reactions, marking and closing.
- One `role="alert"` element is fixed to the bottom of the screen, so it is visible however far
  the person scrolled, without covering the last question. It shows the server's `message` as it
  is, or "Could not reach the server". The next successful action or a route change clears it.
- After a 404 or 409 on a room action, the page calls `getRoom` and shows the new state. A 404
  there shows Not found; otherwise the first message stays visible.

| Refusal | Message from the contract | Where it can appear |
|---|---|---|
| 400 | "A question cannot be empty"; "A question can have at most 280 characters" | posting |
| 400 | "This emoji is not available"; "The request is not valid" | not reachable with the UI's own buttons and stored id |
| 401, 403 | "Only the presenter can do this" | mark as answered, close |
| 404 | "This room does not exist" | load and every room action |
| 404 | "This question does not exist" | vote, react, mark as answered |
| 409 | "The room is closed" | post, vote, react |
| 409 | "The question is answered" | vote, react |
| 409 | "This room is full and cannot take more questions" | post; the draft stays |
| 409 | "No more rooms can be opened right now. Try again later." | open a room |

### Live updates
- After the first `getRoom`, the page opens `watchRoom` and sends its browser id. Each message
  is the whole room and replaces the shown data. The server merges changes that come close
  together, sending a connection at most one message about every 250 ms.
- When the connection ends, the page shows "Reconnecting…" (a `role="status"` element) and calls
  `getRoom`. A 404 shows Not found, which also covers a restart and an expired room. Otherwise
  it connects again, and keeps trying after 1, 2 and 4 seconds, then every 5. The status goes
  away, and the delay resets, at the first message of a new connection.
- When the page becomes visible again, it calls `getRoom`, because a sleeping phone may not
  notice a dead connection. Leaving the room closes the socket and stops the retries.
- An update reuses question elements by question id and never rebuilds the list. It keeps the
  draft, an open confirmation, the keyboard focus and the scroll offset. Moving an element can
  drop focus, so the page restores it without scrolling; scroll anchoring is off for the list.
- The list is not an `aria-live` region. The closed notice and the connection status are
  `role="status"`.
- **Accepted risk:** a question can move just before a tap, so the tap may hit another one.
  Votes and reactions can be taken back while the question and room are open, and the
  confirmation for the one irreversible question action appears inside the question it affects.

### Phone, accessibility and projector
- At 360 px nothing scrolls sideways. Reaction buttons wrap, and long words wrap
  (`overflow-wrap: anywhere`). Touch targets are at least 44 × 44 px, and inputs use at least
  16 px text.
- Vote and reaction buttons are `<button>`s with `aria-pressed`. Their accessible names give the
  action or emoji and the count, for example "Upvote, 2 votes" or "👍 reaction, 1". A pressed
  button differs by a check mark and a thicker border, not only by colour.
- Question text is the most prominent, then votes, then reactions. Presenter actions sit in a
  separate row with their own style.
- On a wide screen the presenter's code and QR panel stay in a side column while the list
  scrolls. Question text is at least 1.25 rem there and the code at least 3 rem.
- The QR image is dark on white with a white margin around it, also in the dark colour scheme,
  and is shown without smoothing.

### Test ids
Items of the same kind share an id. A step that needs a control of one question first finds the
`question` whose `question-text` matches. The approved helpers act on the first match only, so
the first ticket that needs this adds a scoped helper in a new test file.

| Where | `data-testid` |
|---|---|
| Everywhere | `error` |
| Home | `code-input`, `join-button`, `open-room-button`, `presenter-notice`, `service-status` |
| Room states | `room-loading`, `retry-button`, `room-not-found`, `back-home-button`, `empty-state`, `closed-notice`, `connection-status` |
| Room | `room-code` (once per page: in the header), `question-list` |
| Question | `question`, `question-text`, `answered-label`, `vote-button`, `vote-count` |
| Reactions | buttons `reaction-thumbs-up` (👍), `reaction-heart` (❤️), `reaction-joy` (😂), `reaction-thinking` (🤔), `reaction-clap` (👏); each count is the same id with `-count` |
| Participant | `question-input`, `question-counter`, `post-button`, `form-closed`, `unsent-draft` |
| Presenter | `presenter-notice`, `qr-panel`, `qr-toggle`, `qr-code` (the image), `qr-room-code`, `qr-error`, `local-address-warning` |
| Mark as answered | `answer-button`, `answer-confirm`, `answer-confirm-button`, `answer-cancel-button` |
| Close room | `close-button`, `close-confirm`, `close-confirm-button`, `close-cancel-button` |

### Feature files and screens
| Feature | Screens and parts |
|---|---|
| 01 open and join | Home, room header, Not found |
| 02 post questions | participant form, list, refusals |
| 03 upvote | vote button, server order |
| 04 QR code | presenter QR panel; the QR address opens the room |
| 05 live updates | both roles, socket, list updates |
| 06 reactions | reaction buttons; the refused emoji has no control and is tested on the API |
| 07, 08 answered | mark and confirmation, label, disabled buttons; refused attempts without a control are tested on the API |
| 09, 10 closed | close and confirmation, notice, form replaced, disabled buttons, marking still offered |
| 11 data deletion | Not found, also for an open page |
| 12 live answered and closed | both roles, socket, unsent draft |
| 13 limits | Home (server full), participant form (room full) |

## Rejected alternatives
- **A separate presenter URL, or the key in the URL:** a URL gets copied, projected and logged.
- **Paths without `#`:** the server would need a fallback route for every screen.
- **Checking the code on Home before navigating:** a second way to say "not found", while the QR
  address needs that state on the room screen anyway.
- **`window.confirm`:** it blocks the page, cannot have test ids and cannot be styled.
- **Optimistic updates, or sorting in the browser:** a second copy of the server's rules.
- **Rebuilding the list on each message:** it loses focus and open confirmations.
- **A framework:** ruled out by `docs/ui.md` and ADR 0004.

## Consequences
- Tickets share routes, states and test ids. Changing a test id after its test is merged needs a
  human's approval.
- The confirmations and the unsent draft go beyond the spec. Each needs its own browser test,
  and steps that mark or close in the browser must confirm.
- Keeping focus and scroll position takes more code than redrawing the list.
- A person without the stored key cannot get presenter controls back.
- Layout, contrast and projector readability are not fully covered by tests. Each UI ticket
  checks 360 px and a wide screen by hand, in both colour schemes.
