package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/coder/websocket"
)

const (
	// sendInterval is the shortest time between two messages to one connection.
	sendInterval        = 250 * time.Millisecond
	watchRequestTimeout = 10 * time.Second
	messageWriteTimeout = 10 * time.Second
	pingInterval        = 30 * time.Second
)

// watchRoom pushes the room to one browser, at once and after every change.
func (a roomAPI) watchRoom(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")
	if _, ok := a.rooms.find(code); !ok {
		refuse(w, http.StatusNotFound, roomNotFoundMessage)
		return
	}
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // Accept has answered.
	}
	defer func() { _ = conn.CloseNow() }()
	browserID, err := readWatchRequest(r.Context(), conn)
	if err != nil {
		_ = conn.Close(websocket.StatusPolicyViolation, invalidRequestMessage)
		return
	}
	// Subscribed before the first view is taken, so no change is missed.
	changed, unsubscribe, ok := a.rooms.watch(code)
	if !ok {
		return
	}
	defer unsubscribe()
	// The client sends nothing else: more data ends the connection.
	ctx := conn.CloseRead(r.Context())
	go keepAlive(ctx, conn)
	// It ends only when the connection does, which needs no report.
	_ = sendOnChange(ctx, changed, sendInterval, func() error {
		return a.sendRoom(ctx, conn, r, code, browserID)
	})
}

// readWatchRequest reads the first message of a client, which holds its browser
// id and nothing else.
func readWatchRequest(ctx context.Context, conn *websocket.Conn) (string, error) {
	// Not a context deadline: that would drop the connection without status 1008.
	late := time.AfterFunc(watchRequestTimeout, func() {
		_ = conn.Close(websocket.StatusPolicyViolation, invalidRequestMessage)
	})
	defer late.Stop()
	kind, content, err := conn.Read(ctx)
	if err != nil {
		return "", err
	}
	if kind != websocket.MessageText {
		return "", errors.New("the first message is not text")
	}
	return parseWatchRequest(content)
}

func parseWatchRequest(content []byte) (string, error) {
	var fields map[string]any
	if err := json.Unmarshal(content, &fields); err != nil {
		return "", err
	}
	browserID, ok := fields["browserId"].(string)
	if !ok || len(fields) != 1 || !browserIDPattern.MatchString(browserID) {
		return "", errors.New("the first message is not a WatchRequest")
	}
	return browserID, nil
}

// sendRoom writes the room as getRoom would answer it for the browser.
func (a roomAPI) sendRoom(ctx context.Context, conn *websocket.Conn, r *http.Request, code, browserID string) error {
	found, ok := a.rooms.snapshotFor(code, browserID)
	if !ok {
		return errRoomNotFound
	}
	content, err := json.Marshal(a.roomResponseFor(r, found))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, messageWriteTimeout)
	defer cancel()
	return conn.Write(ctx, websocket.MessageText, content)
}

// sendOnChange sends at once and then after changes, leaving at least interval
// between the end of one send and the start of the next. Changes that come
// sooner are merged into the next send. It returns when ctx ends or send fails.
func sendOnChange(ctx context.Context, changed <-chan struct{}, interval time.Duration, send func() error) error {
	for {
		if err := send(); err != nil {
			return err
		}
		pause := time.After(interval)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-changed:
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-pause:
		}
		// The next send shows every change signalled so far.
		select {
		case <-changed:
		default:
		}
	}
}

// keepAlive pings an idle connection, so that a dead one is noticed and closed.
func keepAlive(ctx context.Context, conn *websocket.Conn) {
	ticker := time.NewTicker(pingInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		pingCtx, cancel := context.WithTimeout(ctx, messageWriteTimeout)
		err := conn.Ping(pingCtx)
		cancel()
		if err != nil {
			_ = conn.CloseNow()
			return
		}
	}
}
