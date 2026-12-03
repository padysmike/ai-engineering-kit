# 0005. Santa Q&A contract: participant tokens, polling, one error format

- Status: proposed
- Date: 2026-12-03

## Context
The operations of Santa Q&A are in `api/openapi.yaml`. This ADR records what that file cannot show. Up to 67 devices, mostly phones, share one room. Each person may upvote a question once, so the server must tell devices apart without any login. New questions and upvotes must reach every device within 2 seconds. Nothing is stored.

## Decision
- **Identity.** `createRoom` and `joinRoom` return a `participantToken`, a random 128-bit value in hex. It is valid only in its room. The UI keeps it in `sessionStorage`, so one browser tab is one participant, and sends it as `Authorization: Bearer <token>`. The host is the participant who created the room and has no extra rights yet. Joining counts against the limit of 67 people.
- **Live updates by polling.** While a room is open, the UI calls `getRoom` once a second and redraws the list. The server owns the order and the `tilting` flag, so the browser repeats no rule. 67 devices at one request a second is about 67 small requests a second, which one Go process handles easily.
- **Errors.** Every refusal is `application/json` `{"message": "..."}`, a sentence the UI shows as it is in its alert element.
- **Length checks in the server.** The schema does not limit the question text, so a refused text still matches the contract and the person sees the server's message.

## Consequences
- No event-stream code and no event schemas to test separately. Every update goes through one ordinary, contract-checked operation.
- A change reaches other devices after up to 1 second plus the request time, which is within the 2 seconds the product asks for.
- A tab that is closed loses its token. Rejoining takes a new place in the room, and the old upvotes stay with the old token. This is acceptable for one talk.
- If rooms grow well beyond 67 people, or updates must arrive faster, revisit server-sent events.

## Rejected alternatives
- **Server-sent events (`EventSource`)**: `EventSource` cannot send an `Authorization` header, and `docs/contract.md` forbids tokens in URLs. A `fetch`-based stream works around this, but it adds a reconnect loop and event bodies that the contract check does not verify. That is more code than this room size needs.
- **WebSockets**: a second protocol beside HTTP and a dependency, with no gain at this scale.
- **No token, one vote per IP address**: many phones in one room share one address behind the venue's Wi-Fi.
