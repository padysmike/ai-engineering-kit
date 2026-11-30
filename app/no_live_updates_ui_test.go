package main

// webSocketThatNeverConnects takes the place of the browser's WebSocket. It
// opens nothing and never sends an event.
const webSocketThatNeverConnects = `(() => { window.WebSocket = class extends EventTarget { static CONNECTING = 0; static OPEN = 1; static CLOSING = 2; static CLOSED = 3; readyState = 0; send() {} close() {} }; return true })()`

// withoutLiveUpdates shows a room as a page that has no live updates, for tests
// of a page that is out of date or that loads the room itself after an action.
// It starts the app afresh on the home screen, so it also works for a page that
// is in a room, and then follows the room's address without loading anew.
func withoutLiveUpdates(p *page, code string) {
	p.open("/")
	p.waitForText("service-status", "ok")
	p.evaluate(webSocketThatNeverConnects)
	p.open("/#/rooms/" + code)
	p.waitForText("room-code", code)
}
