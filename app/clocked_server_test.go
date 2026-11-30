package main

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// movableClock stands still until a test moves it.
type movableClock struct {
	mu      sync.Mutex
	current time.Time
}

var clockStart = time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)

const day = 24 * time.Hour

func newMovableClock() *movableClock { return &movableClock{current: clockStart} }

func (c *movableClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.current
}

// setAge moves the clock to that long after clockStart, when a test's rooms are
// opened.
func (c *movableClock) setAge(age time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.current = clockStart.Add(age)
}

// clockedApp is the app with a movable clock, behind one handler that stays
// when the app is replaced.
type clockedApp struct {
	clock   *movableClock
	rooms   atomic.Pointer[roomStore]
	handler atomic.Pointer[http.Handler]
}

func newClockedApp() *clockedApp {
	app := &clockedApp{clock: newMovableClock()}
	app.restart()
	return app
}

// restart replaces the running app with a new one. WebSocket connections that
// are already open stay with the old one, unlike in a real restart, so this
// says nothing about what an open page shows afterwards.
func (a *clockedApp) restart() {
	rooms := newRoomStoreWithClock(a.clock.now)
	handler := newServerFor(rooms, "")
	a.rooms.Store(rooms)
	a.handler.Store(&handler)
}

func (a *clockedApp) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	(*a.handler.Load()).ServeHTTP(w, r)
}

// expireRooms lets the rooms opened at clockStart reach the end of their life
// and removes them, as the cleanup does.
func (a *clockedApp) expireRooms() {
	a.clock.setAge(roomLifetime)
	a.rooms.Load().removeExpired()
}

// serveFrom points a UI that has no visitor yet at the clocked app. The app
// stays behind the UI's own contract check, so closing the UI reports its
// violations.
func (ui *uiServer) serveFrom(app *clockedApp) {
	server := httptest.NewServer(ui.contract.wrap(app))
	ui.url = server.URL
	ui.mu.Lock()
	defer ui.mu.Unlock()
	// stop runs these last first, so the server closes after the browser.
	ui.stops = slices.Insert(ui.stops, 0, server.Close)
}
