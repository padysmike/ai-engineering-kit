# 0007. Rooms live only in the server's memory

- Status: proposed
- Date: 2026-12-03

## Context
The client asked for "a session per room, we do not store data". A room lasts one talk, with at most 67 people and in practice a few hundred questions. Nothing about a room is needed after the talk. The questions are anonymous, but people may still type personal things into them.

## Decision
One Go process keeps every room in a map from room code to room, guarded by one `sync.Mutex`. A room holds its participants (token set), its questions in creation order, and per question the set of tokens that upvoted it. Nothing is written to disk, a database or a log; question texts are never logged. A restart of the server ends every room.

The store is a small type behind the use cases (`docs/architecture.md`, rule 6): the read-decide-write of "upvote once" and "at most 67 people" happens inside one locked call. Room codes are 6 characters from A–Z and 0–9, drawn at random and retried on a clash; tokens are 128 random bits from `crypto/rand`. The clock and the random source are injected so tests are deterministic.

## Consequences
- No database to run, migrate or secure, and no personal data at rest. This matches what the client asked for.
- The app runs as exactly one instance. Two instances would each see different rooms, so scaling out needs a shared store, and this ADR would be superseded.
- A crash or a deploy during a talk loses the room. Deploy between talks.
- Rooms are never removed, so memory grows with every room created until a restart. At the expected scale (a few rooms a day, under 1 MB each) that is fine. Expiring idle rooms is later work, if it is ever needed.
- One mutex for all rooms is simple and at about 70 requests a second is far from a bottleneck.

## Rejected alternatives
- **SQLite or another database:** persistence the client explicitly does not want, plus a dependency and data at rest to protect.
- **PHP sessions, as in the client's stack:** a PHP session belongs to one visitor, not to a room, so sharing a room across 67 devices would need a store anyway. See ADR 0008.
- **Redis:** a second service to run for data that may be lost.
