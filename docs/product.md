# Product: Santa Q&A

A web tool for a talk or a meeting. People in the room send questions from their phone or laptop and upvote the ones they want answered. The speaker answers the most upvoted question first.

The client's notes were in Czech. This document is the English version, with the decisions taken since.

## Who uses it
- **Host:** the speaker. Creates a room and shares its code with the audience.
- **Participant:** anyone in the audience, on a phone or a PC. Joins the room with its code. There is no sign-up and no login.

Up to 67 people take part in one room, the host included.

## Features
1. **Create a room.** The host creates a room and gets a short room code to show to the audience.
2. **Join a room.** A participant enters the room code and is in the room. The device remembers it is in the room for as long as the browser tab is open.
3. **Ask a question.** A participant types a question of 1 to 280 characters and sends it. Questions are anonymous.
4. **See the questions.** Everybody in the room sees all questions in one clear list: the text and the number of upvotes. New questions and new upvotes show up on every device within 2 seconds, without reloading.
5. **Upvote.** A participant upvotes a question. Each participant can upvote each question once. The list is ordered by upvotes, most first; questions with the same count are ordered oldest first.
6. **Phone and desktop.** The page works on a phone 360 pixels wide and on a desktop screen.
7. **Waving Santa.** When a participant upvotes, a Santa appears on their screen and waves. When a participant sends a question, Santa gestures and makes a sound. A mute button turns the sound off. Browsers allow sound only after the person has tapped or clicked the page, which upvoting and sending already are.
8. **Tilting room.** Once a room holds 67 questions, the question list starts to tilt left and right on every device. People who asked their system to reduce motion see a still list.

## Later
- **Smart grouping:** questions that ask the same thing are grouped together. Not planned yet; it needs its own product discussion (how to detect similar questions, and whether upvotes merge).
- Marking a question as answered, closing a room, moderation.

## Limits and data
- One room is one session. Rooms, questions and upvotes live only in the server's memory. Nothing is stored; a restart of the server ends every room.
- At most 67 participants per room. The 68th device is refused with a message.
- One upvote per participant per question.

## Technology
The client asked for jQuery and PHP. We build it with the stack of this repository instead: a Go server and plain JavaScript modules without a framework, tested in a headless browser. The reasons are recorded in an ADR.

## Roadmap
- **PoC:** create and join a room, ask questions, see them live, upvote. It proves the riskiest part: many devices see the same list update live.
- **MVP (today):** the room limit of 67, phone and desktop layouts, the waving Santa, the tilting room.
- **Later:** smart grouping and the items under "Later".
