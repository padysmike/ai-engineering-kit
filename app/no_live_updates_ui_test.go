package main

import "strings"

// presenterSuffix ends the address of a room's presenter view.
const presenterSuffix = "/present"

// roomPath is the path that shows the room again as the page shows it now: the
// presenter's if the page is at it, and otherwise the room's own. Call it
// before the page leaves the room.
func (p *page) roomPath(code string) string {
	path := "/#/rooms/" + code
	if strings.HasSuffix(p.location(), path+presenterSuffix) {
		return path + presenterSuffix
	}
	return path
}

// isRoomAddress reports whether an address shows the room with the code, as a
// participant or as its presenter.
func isRoomAddress(address, code string) bool {
	return strings.HasSuffix(strings.TrimSuffix(address, presenterSuffix), "/#/rooms/"+code)
}

// webSocketThatNeverConnects takes the place of the browser's WebSocket. It
// opens nothing and never sends an event.
const webSocketThatNeverConnects = `(() => { window.WebSocket = class extends EventTarget { static CONNECTING = 0; static OPEN = 1; static CLOSING = 2; static CLOSED = 3; readyState = 0; send() {} close() {} }; return true })()`

// withoutLiveUpdates shows a room as a page that has no live updates, for tests
// of a page that is out of date or that loads the room itself after an action.
// It starts the app afresh on the home screen, so it also works for a page that
// is in a room, and then follows the room's address without loading anew.
func withoutLiveUpdates(p *page, code string) {
	path := p.roomPath(code)
	p.open("/")
	p.waitForText("service-status", "ok")
	p.evaluate(webSocketThatNeverConnects)
	p.open(path)
	p.waitForText("room-code", code)
}
