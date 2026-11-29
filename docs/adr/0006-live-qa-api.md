# 0006. Live Q&A API: identity, errors and live updates

- Status: proposed
- Date: 2026-11-29

## Context
The operations and their schemas are in `api/openapi.yaml` (ADR 0003). The file cannot show why
callers are identified the way they are, how live updates work or what was rejected. The product
has no accounts, collects no personal data, lets each browser vote and react once, gives the
presenter a secret key, and pushes changes over WebSockets.

## Decision
- **Browser id.** Each browser makes its own random id (a UUID built with
  `crypto.getRandomValues`, because `crypto.randomUUID` is missing on a page served over plain
  HTTP from another host), keeps it in `localStorage` and sends it in the `X-Browser-Id` header
  where the answer or the rule depends on who asks. Posting a question does not send it. The
  server never sends an id to anyone.
- **Presenter key.** `openRoom` answers with a random, unguessable key for that room. The browser
  keeps it in `localStorage` under the room code and sends it as `Authorization: Bearer`, only to
  presenter operations. Reading a room needs the code only, so the presenter and participants get
  the same room data.
- **Errors.** Every refusal is `{"message": "..."}`, the default of `docs/contract.md`. The UI
  shows the message as it is. A full server or room answers 409, like every refusal because of
  the server's state.
- **Rules stay in the server.** Request schemas check shape only. Text limits and the emoji set
  are checked by the server, because the contract check also fails a test on an invalid request,
  and the scenarios send values that must be refused. The server also sorts the questions.
- **Question text.** The server trims surrounding whitespace, then counts Unicode code points:
  1 to 280. A text of only whitespace is empty. A character counter in the UI must count the same
  way. An emoji made of several code points counts as several.
- **Live updates** use a WebSocket per open room, as the product doc says, instead of the
  `text/event-stream` default of `docs/contract.md`. The client sends its browser id as the first
  message. The server then sends the whole room, personalised for that id, at once and after every
  change. Actions are HTTP requests, never WebSocket messages, so they work and are tested without
  the socket. Each connection gets its own message, so no viewer receives another viewer's state,
  and the client keeps no vote or reaction state beside the last room it received.
- **At most one message per 250 ms** goes to each connection. Changes in between are merged
  into the next message, which shows the latest room. This leaves room within the 1 second of
  the spec. Each message stays the whole room.
- **Reactions** are added with `PUT` and removed with `DELETE` on the emoji's own path, so a
  repeated request is harmless. The UI chooses by the `reacted` flag.
- **WebSocket library:** `github.com/coder/websocket`, approved by a human.
- **QR code:** the server draws it as a PNG, so the UI needs no JavaScript library and no build
  step. A human approved a Go encoder. The proposed library is `github.com/makiuchi-d/gozxing`,
  which can also be the approved test decoder. The contract does not depend on it.
- **Join URL host:** the optional environment variable `PUBLIC_URL` is the base of the join URL:
  scheme, host and, if needed, port, without a path, for example `https://qa.example.com`. A
  trailing slash is ignored. Without it, the server falls back to the scheme and host of the
  request. The route of the room in the UI follows the base. The server builds this address in one
  place, for the QR code and for the `joinUrl` field of `openRoom` and of the room (`getRoom` and
  the WebSocket messages), so the page can show where the QR code leads. The first ticket that
  implements `joinUrl` adds the variable to `.env.example`.
- **A deployment behind a proxy that ends TLS must set `PUBLIC_URL`**, and so must one behind a
  proxy that changes the host.
- **Warning for presenters:** without `PUBLIC_URL`, a page opened on `localhost` gives a QR code
  that phones cannot use. Set `PUBLIC_URL`, or open the page at an address that phones can reach.
- The ticket that first uses a library adds it to `go.mod`.

## Consequences
- A new, missed or reordered change needs no special handling: each message replaces the whole
  state, and a reconnect starts from a fresh one.
- Every message is the whole room, sent to each client. The sizes below are for the worst case
  the caps allow in one room, 500 questions of 280 characters, with 50 clients. They are
  computed from compact, uncompressed sample JSON made with Go's `encoding/json`. "Sustained"
  means changes arrive all the time, so each client gets 4 messages a second. 1 MB is 1,000,000
  bytes.

  | Question text | One message | To 50 clients | Sustained, per second |
  |---|---|---|---|
  | ASCII letters | 0.29 MB | 14.5 MB | 58 MB |
  | 4-byte characters, such as most emoji | 0.71 MB | 35.5 MB | 142 MB |
  | Characters that Go escapes as 6 bytes, such as `<` | 0.99 MB | 49.5 MB | 198 MB |

  With 80 ASCII letters a question, a message is 0.19 MB: 38 MB a second sustained. The limit of
  4 messages a second bounds bursts of changes, but does not make a message smaller. A venue
  network may well not carry the worst case within 1 second; nothing here is load-tested.
- **Risk accepted by michal for the MVP:** at the cap of 500 questions with changes all the
  time, the message size and traffic above remain, and updates may then take longer than 1 second.
  See Later.
- A person who clears the browser's storage or uses a second browser can vote again. Without
  accounts this is accepted.
- Whoever learns a browser id can change that browser's votes and reactions. The server must not
  log it.
- The contract check sees only the WebSocket upgrade. Tests of live updates must check the
  messages against the `WatchRequest` and `Room` schemas.
- `watchRoom` passes the contract check without changing it. The check's response writer is not
  an `http.Hijacker`; `coder/websocket` (checked with v1.8.15) follows its `Unwrap` to take over
  the connection and writes status 101 through `WriteHeader`, which the check records. The
  handler must pass its response writer to `websocket.Accept`, and any other wrapper around it
  needs `Unwrap` too. The check judges the upgrade when the handler returns, so a test must end
  the connection and wait for that before it relies on the result.
- `coder/websocket` refuses messages over 32 KiB by default. A room message can be larger, so a
  Go test client must raise the limit with `SetReadLimit`. The server keeps the default for what
  it reads.
- `websocket.Accept` refuses an upgrade from another origin by default. Keep that default.

## Later
- **Send only the changes** if a real room hits this limit.

## Rejected alternatives
- **Server-sent events:** the check and `docs/contract.md` support them, and they need no
  dependency, but the product doc asks for WebSockets.
- **One operation that toggles a reaction:** a retried request or a double tap would undo it.
- **A message for every change:** during busy voting, the number of whole-room messages would
  have no limit.
- **A "something changed" message followed by `getRoom`:** every change would cause one more
  request from every client.
- **Messages with only the change:** less traffic, but more shapes, and the client has to handle
  order and gaps and keep its own copy of the sorting rule.
- **The browser id in the WebSocket URL or the subprotocol header:** URLs end up in logs, and the
  subprotocol header is not meant to carry identity.
- **Drawing the QR code in the browser:** it needs a vendored JavaScript library or an encoder
  of our own.
- **A cookie for identity:** it is sent without the page asking, which needs protection against
  cross-site requests.
- **An id issued by the server:** one more operation, and no stronger without accounts.
- **A separate join operation:** the server would have to keep participants, which no scenario
  needs.
