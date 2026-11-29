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
- **Live updates** use a WebSocket per open room, as the product doc says, instead of the
  `text/event-stream` default of `docs/contract.md`. The client sends its browser id as the first
  message. The server then sends the whole room, personalised for that id, at once and after every
  change. Actions are HTTP requests, never WebSocket messages, so they work and are tested without
  the socket.

## Consequences
- A new, missed or reordered change needs no special handling: each message replaces the whole
  state, and a reconnect starts from a fresh one.
- Every change sends the whole room to each client. Estimated from compact, uncompressed sample
  JSON, with 80-character ASCII questions a message is about 38 kB at 100 questions and 190 kB at
  the cap of 500: about 2 MB and 10 MB per change for 50 clients. With 280 characters each, 500
  questions make 290 kB, about 15 MB per change; other alphabets and emoji take more bytes.
  Revisit with change messages if that is too slow on the venue's network.
- A person who clears the browser's storage or uses a second browser can vote again. Without
  accounts this is accepted.
- Whoever learns a browser id can change that browser's votes and reactions. The server must not
  log it.
- The contract check sees only the WebSocket upgrade. Tests of live updates must check the
  messages against the `WatchRequest` and `Room` schemas.
- The Go standard library has no WebSocket server. The live updates ticket needs a library, which
  a human has to approve. The contract check wraps the response writer and offers the connection
  only through `Unwrap`, so the library must take it over through `http.ResponseController` (or
  follow `Unwrap`), and must report status 101 through `WriteHeader`.

## Rejected alternatives
- **Server-sent events:** the check and `docs/contract.md` support them, and they need no
  dependency, but the product doc asks for WebSockets.
- **A "something changed" message followed by `getRoom`:** every change would cause one more
  request from every client.
- **Messages with only the change:** less traffic, but more shapes, and the client has to handle
  order and gaps and keep its own copy of the sorting rule.
- **The browser id in the WebSocket URL or the subprotocol header:** URLs end up in logs, and the
  subprotocol header is not meant to carry identity.
- **A cookie for identity:** it is sent without the page asking, which needs protection against
  cross-site requests.
- **An id issued by the server:** one more operation, and no stronger without accounts.
- **A separate join operation:** the server would have to keep participants, which no scenario
  needs.
