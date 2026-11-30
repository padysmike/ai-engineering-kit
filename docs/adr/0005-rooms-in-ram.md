# 0005. Rooms live in RAM and expire after 30 days

- Status: proposed
- Date: 2026-11-29

## Context
A room holds its questions, votes, reactions, answered marks, closed flag and presenter key. The
product doc limits the size to about 50 people per room, a few rooms at once and a few hundred
posts per room, which fits in a few megabytes. It runs as one process with no external services,
and it promises that a restart deletes everything. The spec adds that a room lives 30 days: it
still works on day 29, it is gone at day 30, and activity does not extend it. A test cannot wait
30 days.

## Decision
- All data is kept only in the memory of the server process: no database, no files. A restart
  deletes everything.
- The data belongs to the server instance, not to package-level variables, so a new instance
  starts empty. This is how a test restarts the server.
- One type owns the rooms. All access goes through it, and it is safe for concurrent requests. A
  check and the change that depends on it (one vote per person, room still open, question not
  answered) happen as one operation.
- A room expires when 30 days (30 × 24 hours) have passed since it was opened. Only the opening
  time counts.
- From that moment every lookup treats the room as missing, whether or not it has been removed
  yet. The server also removes expired rooms from memory regularly, so their data is deleted even
  if nobody asks for them again. The first ticket that implements expiry sets the interval, and
  says how an open WebSocket connection to an expired room ends.
- Expired rooms are removed every minute. Removing a room ends its WebSocket connections with
  close status 1000 and the reason "This room does not exist". The page then calls `getRoom`, as
  after any close, gets 404 and shows Not found. An action on an expired room is refused at
  once, but an open page that nobody touches can show the room for up to a minute longer.
- A server holds at most 100 open rooms, and a room at most 500 questions. Opening a room or
  posting a question over a cap is refused with a clear message, and nothing already stored
  changes. A closed room counts until it expires. An expired room no longer counts, whether or
  not it has been removed yet. Checking a cap and adding to what it counts happen as one
  operation. The two numbers are settings of the room store: production uses these, and tests may
  lower them. The reason: opening a room needs no account, all data is in memory, and a server
  that runs out of memory crashes, which would wipe every room, including one in use.
- The current time comes from a clock passed into the server. Production passes `time.Now`; tests
  pass a clock they can move. Code that handles rooms never reads the time directly. `newServer()` keeps
  working without arguments, because approved tests call it.
- No storage interface yet. `docs/architecture.md` adds a port when a second adapter appears.

## Consequences
- No database to install, secure, migrate or back up, and no new dependency. Tests stay fast.
- Deletion is simple to explain: nothing survives the process, and nothing outlives 30 days.
- Every restart, deployment or crash ends all rooms, including one in use during a talk. Deploy
  between talks.
- Only one server instance can run, because another one would not see its rooms.
- The caps stop rooms and questions from growing without end. They are not a limit on total
  memory: votes and reactions are not capped, and a script can make up new anonymous browser ids.
  Request sizes and open connections are not limited by this decision either.
- Anyone can use up the caps. A script that opens 100 rooms stops presenters from opening more
  until those rooms expire or the server restarts, and one that posts 500 questions fills a room.
- The expiry tests move the clock and never sleep. They check what a client can observe: removal
  from memory needs its own Go test.

## Rejected alternatives
- **Postgres now:** an external service to run and test against, for data that is small and
  short-lived, and it contradicts "one process, no external services".
- **SQLite or snapshot files:** rooms would survive a restart, which the product doc and the spec
  rule out, and data on disk needs its own deletion and backup rules.
- **An external in-memory store** (for example Redis): another service with no benefit for one
  process.
- **Reading `time.Now` directly:** expiry could only be tested by waiting or by changing a room's
  opening time from the outside.

## Cost of leaving
Moving to Postgres later, for example for the optional persistent storage under "Later" in the
product doc:

- **Requirements first.** "No database, no files" and "a restart deletes everything" are in the
  product doc, and the spec has the scenario "A restart deletes all rooms". Once that scenario is
  merged, a human must approve replacing it.
- **Code.** Introduce a port where the rooms are used and write a Postgres adapter for it. With
  one owning type this stays in one area, but its operations gain a context and errors that the
  callers must handle.
- **Atomicity.** Rules guarded in memory move to constraints and transactions: unique room codes,
  one vote per person and question, one reaction per person, question and emoji, no new questions
  in a closed room, and no change to the votes and reactions of an answered question or a closed
  room. The caps of 100 open rooms and 500 questions per room must also hold when requests
  arrive at the same time.
- **Expiry.** The injected clock stays. Lookups filter on the opening time, and a regular delete
  removes expired rooms and everything in them.
- **Privacy.** Presenter keys and anonymous browser ids would be on disk. Backups and logs must
  not keep rooms beyond 30 days.
- **Operations and tests.** A database to run, secure, upgrade and migrate; a driver dependency,
  which needs approval; and Postgres in the check image, because the gate runs without network.
- **Several instances.** A shared database alone is not enough: live updates would also have to
  travel between instances.
- **Data.** There is nothing to migrate if the switch happens with a restart, which deletes all
  rooms anyway.
