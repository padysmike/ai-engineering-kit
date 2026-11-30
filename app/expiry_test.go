package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// checkedServerOn is the app on a store of the test's choice, behind a contract
// check that fails t at the end of the test.
func checkedServerOn(t *testing.T, rooms *roomStore) http.Handler {
	t.Helper()
	check, err := newContractCheck()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := check.err(); err != nil {
			t.Error(err)
		}
	})
	return check.wrap(newServerFor(rooms, ""))
}

func TestRoomStore_Lifetime(t *testing.T) {
	tests := []struct {
		name  string
		age   time.Duration
		found bool
	}{
		{"WHEN 29 days have passed THEN the room is found", 29 * day, true},
		{"WHEN 30 days are a nanosecond away THEN the room is found", 30*day - time.Nanosecond, true},
		{"WHEN exactly 30 days have passed THEN the room is missing", 30 * day, false},
		{"WHEN 31 days have passed THEN the room is missing", 31 * day, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clock := newMovableClock()
			rooms := newRoomStoreWithClock(clock.now)
			opened := rooms.open()
			clock.setAge(tc.age)

			_, found := rooms.find(strings.ToLower(opened.code))

			if found != tc.found {
				t.Errorf("found = %t, want %t", found, tc.found)
			}
		})
	}
}

func TestExpiredRoom_EveryOperation_IsNotFound(t *testing.T) {
	clock := newMovableClock()
	server := checkedServerOn(t, newRoomStoreWithClock(clock.now))
	opened := requestOpenRoom(t, server)
	requestPostQuestion(server, opened.Code, questionBody("Gone soon?"))
	clock.setAge(roomLifetime)
	tests := []struct {
		name    string
		request func() *httptest.ResponseRecorder
	}{
		{"WHEN the room is loaded THEN it answers 404", func() *httptest.ResponseRecorder { return requestRoom(server, opened.Code, testBrowserID) }},
		{"WHEN the QR code is asked for THEN it answers 404", func() *httptest.ResponseRecorder { return requestQRCode(server, opened.Code, "example.com") }},
		{"WHEN a question is posted THEN it answers 404", func() *httptest.ResponseRecorder {
			return requestPostQuestion(server, opened.Code, questionBody("Too late?"))
		}},
		{"WHEN a question is upvoted THEN it answers 404", func() *httptest.ResponseRecorder {
			return requestVote(server, http.MethodPut, opened.Code, "1", testBrowserID)
		}},
		{"WHEN a vote is taken back THEN it answers 404", func() *httptest.ResponseRecorder {
			return requestVote(server, http.MethodDelete, opened.Code, "1", testBrowserID)
		}},
		{"WHEN the presenter closes the room THEN it answers 404", func() *httptest.ResponseRecorder {
			return requestCloseRoom(server, opened.Code, "Bearer "+opened.PresenterKey)
		}},
		{"WHEN a question is marked as answered THEN it answers 404", func() *httptest.ResponseRecorder {
			return requestMarkAnswered(server, opened.Code, "1", opened.PresenterKey)
		}},
		{"WHEN a reaction is added THEN it answers 404", func() *httptest.ResponseRecorder {
			return requestReaction(server, http.MethodPut, opened.Code, "1", "👍", testBrowserID)
		}},
		{"WHEN a reaction is removed THEN it answers 404", func() *httptest.ResponseRecorder {
			return requestReaction(server, http.MethodDelete, opened.Code, "1", "👍", testBrowserID)
		}},
		{"WHEN the room is watched THEN it answers 404", func() *httptest.ResponseRecorder {
			rec := httptest.NewRecorder()
			server.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/rooms/"+opened.Code+"/updates", nil))
			return rec
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.request(); got.Code != http.StatusNotFound || !strings.Contains(got.Body.String(), roomNotFoundMessage) {
				t.Errorf("answer = %d %s", got.Code, got.Body)
			}
		})
	}
}

func TestRoomStore_ActivityNearTheEnd_DoesNotExtendTheRoomsLife(t *testing.T) {
	clock := newMovableClock()
	rooms := newRoomStoreWithClock(clock.now)
	opened := rooms.open()
	clock.setAge(29 * day)
	if _, err := rooms.addQuestion(opened.code, "Day 29?"); err != nil {
		t.Fatal(err)
	}
	clock.setAge(30 * day)

	_, err := rooms.addQuestion(opened.code, "Day 30?")

	if !errors.Is(err, errRoomNotFound) {
		t.Errorf("err = %v, want %v", err, errRoomNotFound)
	}
}

func TestRoomStore_RemoveExpired_DeletesOnlyExpiredRoomsAndEndsTheirWatches(t *testing.T) {
	clock := newMovableClock()
	rooms := newRoomStoreWithClock(clock.now)
	old := rooms.open()
	clock.setAge(day)
	young := rooms.open()
	oldChanges, leaveOld, _ := rooms.watch(old.code)
	youngChanges, _, _ := rooms.watch(young.code)
	clock.setAge(30 * day)

	rooms.removeExpired()
	leaveOld()

	if _, kept := rooms.rooms[old.code]; kept {
		t.Error("the expired room is still in memory")
	}
	if _, kept := rooms.rooms[young.code]; !kept {
		t.Error("the room that has not expired is gone")
	}
	select {
	case _, open := <-oldChanges:
		if open {
			t.Error("the expired room's watch got a change, want its end")
		}
	default:
		t.Error("the expired room's watch has not ended")
	}
	if len(youngChanges) != 0 {
		t.Error("the other room's watcher was signalled")
	}
}

func TestRoomStore_CodeOfAnExpiredRoom_IsFreeAndItsWatchEnds(t *testing.T) {
	clock := newMovableClock()
	rooms := newRoomStoreWithClock(clock.now)
	rooms.newCode = func() string { return "AAAAAA" }
	first := rooms.open()
	changes, _, _ := rooms.watch(first.code)
	clock.setAge(roomLifetime)

	second := rooms.open()

	if second.code != first.code || second.presenterKey == first.presenterKey {
		t.Fatalf("second room = %+v after %+v", second, first)
	}
	select {
	case _, open := <-changes:
		if open {
			t.Error("the old watch got a change, want its end")
		}
	default:
		t.Error("the old watch has not ended")
	}
}

func TestRoomStore_RemoveExpiredOn_RemovesAtATickUntilCancelled(t *testing.T) {
	clock := newMovableClock()
	rooms := newRoomStoreWithClock(clock.now)
	rooms.open()
	ticks := make(chan time.Time)
	ctx, cancel := context.WithCancel(context.Background())
	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		rooms.removeExpiredOn(ctx, ticks)
	}()
	clock.setAge(roomLifetime)

	ticks <- time.Time{}
	cancel()

	select {
	case <-stopped:
	case <-time.After(time.Second):
		t.Fatal("the cleanup did not stop")
	}
	if len(rooms.rooms) != 0 {
		t.Errorf("%d rooms are left", len(rooms.rooms))
	}
}

func TestRoomStore_RemoveExpiredEvery_RemovesWithoutBeingAsked(t *testing.T) {
	clock := newMovableClock()
	rooms := newRoomStoreWithClock(clock.now)
	rooms.open()
	clock.setAge(roomLifetime)
	ctx, cancel := context.WithCancel(context.Background())
	var cleanup sync.WaitGroup
	defer cleanup.Wait()
	defer cancel()

	cleanup.Go(func() { rooms.removeExpiredEvery(ctx, time.Millisecond) })

	deadline := time.Now().Add(time.Second)
	for {
		rooms.mu.Lock()
		left := len(rooms.rooms)
		rooms.mu.Unlock()
		if left == 0 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%d rooms are left", left)
		}
		time.Sleep(time.Millisecond)
	}
}

func TestWatchRoom_RoomRemovedAfterExpiry_ClosesNormallyAndSaysWhy(t *testing.T) {
	clock := newMovableClock()
	rooms := newRoomStoreWithClock(clock.now)
	checked := checkedServerOn(t, rooms)
	var running sync.WaitGroup
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		running.Add(1)
		defer running.Done()
		checked.ServeHTTP(w, r)
	}))
	t.Cleanup(func() {
		server.Close()
		running.Wait()
	})
	conn := watchAs(t, server, openLiveRoom(t, server).Code, testBrowserID)
	nextRoom(t, conn)
	clock.setAge(roomLifetime)

	rooms.removeExpired()
	_, content, err := conn.Read(testContext(t))

	var closed websocket.CloseError
	if !errors.As(err, &closed) || closed.Code != websocket.StatusNormalClosure || closed.Reason != roomNotFoundMessage {
		t.Errorf("read %q, %v; want status 1000 %q", content, err, roomNotFoundMessage)
	}
}

// The clocked app stands in for the app of a scenario's UI, so it must not hide
// anything the UI's contract check would catch, also after a restart.
func TestClockedApp_BehindAUI_KeepsTheContractCheckAlsoAfterARestart(t *testing.T) {
	tests := []struct {
		name    string
		prepare func(*clockedApp)
	}{
		{"WHEN the app is running THEN a request outside the contract is reported", func(*clockedApp) {}},
		{"WHEN the app has restarted THEN a request outside the contract is reported", (*clockedApp).restart},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			check, err := newContractCheck()
			if err != nil {
				t.Fatal(err)
			}
			ui, app := &uiServer{contract: check}, newClockedApp()
			ui.serveFrom(app)
			tc.prepare(app)
			response, err := http.Post(ui.url+"/api/rooms/NOROOM/questions", "application/json", strings.NewReader(`{"wrong":1}`))
			if err != nil {
				t.Fatal(err)
			}
			_ = response.Body.Close()

			reported := ui.close()

			if reported == nil || !strings.Contains(reported.Error(), "POST /api/rooms/NOROOM/questions: request:") {
				t.Errorf("closing the UI reported %v", reported)
			}
		})
	}
}
