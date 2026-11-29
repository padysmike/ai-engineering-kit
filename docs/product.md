# Product: Live Q&A

A tool for sending questions from a phone or a laptop during a talk. Voting decides which
questions the presenter answers first.

## Who uses it
- **Presenter**: opens a room, shows its QR code on the projector, reads the questions in vote
  order and marks them as answered.
- **Participant**: scans the QR code, posts questions anonymously, upvotes and reacts with emoji.

## Features and look
- **Join by QR code.** The presenter opens a room and gets a QR code and a room code of 6 letters
  and digits, not case-sensitive. Scanning the QR code (or typing the code) opens the room in the
  browser. No account, no app to install.
- **Anonymous posts.** A participant writes a question and sends it. No name or e-mail is asked
  for; other people see only the text.
- **Emoji reactions.** Anyone in the room can react to a post with an emoji from a fixed set:
  👍 ❤️ 😂 🤔 👏. Each person can add each emoji once per post; tapping the same emoji a second time
  removes their reaction.
- **Upvoting.** Each person can upvote a post once and take the vote back. The list is sorted by
  votes, most voted first; ties keep the older post first.
- **Live updates.** New posts, votes and reactions, answered marks and the closing of the room
  appear for everyone within a second, without a page reload.
- **Answered.** The presenter can mark a post as answered; it moves below the open questions. The
  mark is final: it cannot be undone. The post's votes and reactions are frozen: nobody can add
  one or take one back.
- **Closing a room.** The presenter can close the room. People can still join it and read it.
  Nobody can post, and all votes and reactions are frozen: nobody can add one or take one back,
  not even their own reaction. The presenter can still mark posts as answered.
- **Look.** One simple page, mobile first, large touch targets, readable on a projector. The same
  page works on a laptop.

## System design
- **Data:** rooms, posts, votes and reactions, kept only in RAM. No database, no files. A restart
  deletes everything.
- **Size:** about 50 people per room, a few rooms at once. Posts up to 280 characters. At this size
  everything fits in a few megabytes.
- **Limits:** at most 100 open rooms per server and 500 questions per room. Anything over a limit is
  refused with a clear message, and nothing already stored changes. A closed room counts toward the
  room limit until it expires; expired and deleted rooms do not count.
- **Devices:** phone and laptop, current browsers.
- **Architecture:** one Go server serves the web page and a JSON API, and pushes changes to the
  browsers over WebSockets. The front end is JavaScript with a small framework or none (see
  `docs/ui.md`). One process, no external services.
- **Test dependencies:** a Go QR decoder is approved for tests, to check what the QR code holds.
- **Identity:** each browser gets a random anonymous id (kept in the browser) so that one person
  votes and reacts only once. The presenter gets a secret room key when opening the room. The key
  is kept in that browser, so the presenter can act as presenter on that device only.

## Regulation
- **Personal data:** none collected. Posts are anonymous; we store no names, e-mails, IP addresses
  or device data. The random browser id is not linked to a person.
- **Deletion:** all data disappears when the server restarts. Until a restart, a room lives exactly
  30 days from when it was opened; then it is deleted with everything in it. Activity does not
  extend this.
- **Content:** the presenter is responsible for the room; they can close it at any time.

## Roadmap
- **PoC:** open a room, join by room code, post anonymously, upvote, list sorted by votes.
- **MVP (today):** QR code, emoji reactions, live updates over WebSockets, mark as answered,
  close a room, deletion after 30 days.
- **Later:** presenter moderation (hide a post), several presenters per room, export of the
  questions at the end, a dark mode for the projector, optional persistent storage.
