package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/getkin/kin-openapi/openapi3"
)

const secondViewerID = "another-browser-id-0002"

// liveServer is the contract-checked app on a real port. When the test ends it
// waits for every handler, because the contract check judges an upgrade only
// when its handler returns.
func liveServer(t *testing.T) *httptest.Server {
	t.Helper()
	checked := contractCheckedServer(t)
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
	return server
}

func testContext(t *testing.T) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func dialRoom(t *testing.T, server *httptest.Server, code string) *websocket.Conn {
	t.Helper()
	conn, response, err := websocket.Dial(testContext(t), server.URL+"/api/rooms/"+code+"/updates", nil)
	if err != nil {
		t.Fatalf("dialing: %v (%v)", err, response)
	}
	conn.SetReadLimit(4 << 20)
	t.Cleanup(func() { _ = conn.CloseNow() })
	return conn
}

func watchAs(t *testing.T, server *httptest.Server, code, browserID string) *websocket.Conn {
	t.Helper()
	conn := dialRoom(t, server, code)
	request := map[string]any{"browserId": browserID}
	checkSchema(t, "WatchRequest", request)
	content, _ := json.Marshal(request)
	if err := conn.Write(testContext(t), websocket.MessageText, content); err != nil {
		t.Fatalf("sending the WatchRequest: %v", err)
	}
	return conn
}

func checkSchema(t *testing.T, name string, value any) {
	t.Helper()
	doc, err := openapi3.NewLoader().LoadFromFile(contractPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.Components.Schemas[name].Value.VisitJSON(value); err != nil {
		t.Errorf("%v breaks the schema %s: %v", value, name, err)
	}
}

// nextRoom reads the next message and checks it against the Room schema.
func nextRoom(t *testing.T, conn *websocket.Conn) roomResponse {
	t.Helper()
	kind, content, err := conn.Read(testContext(t))
	if err != nil || kind != websocket.MessageText {
		t.Fatalf("reading a room message: %v %v", kind, err)
	}
	var decoded any
	var room roomResponse
	if err := json.Unmarshal(content, &decoded); err != nil {
		t.Fatal(err)
	}
	checkSchema(t, "Room", decoded)
	if err := json.Unmarshal(content, &room); err != nil {
		t.Fatal(err)
	}
	return room
}

func call(t *testing.T, server *httptest.Server, method, path, body string, headers map[string]string) int {
	t.Helper()
	request, err := http.NewRequestWithContext(testContext(t), method, server.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		request.Header.Set("Content-Type", "application/json")
	}
	for name, value := range headers {
		request.Header.Set(name, value)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	return response.StatusCode
}

func openLiveRoom(t *testing.T, server *httptest.Server) openedRoomResponse {
	t.Helper()
	response, err := http.Post(server.URL+"/api/rooms", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	var opened openedRoomResponse
	if err := json.NewDecoder(response.Body).Decode(&opened); err != nil {
		t.Fatal(err)
	}
	return opened
}

func TestWatchRoom_EachChange_ArrivesWithinASecondWithTheViewersOwnVote(t *testing.T) {
	server := liveServer(t)
	opened := openLiveRoom(t, server)
	voter := watchAs(t, server, strings.ToLower(opened.Code), testBrowserID)
	other := watchAs(t, server, opened.Code, secondViewerID)
	first := nextRoom(t, voter)
	nextRoom(t, other)
	if first.Code != opened.Code || len(first.Questions) != 0 || first.JoinURL != opened.JoinURL || !strings.HasPrefix(first.JoinURL, "http://") {
		t.Fatalf("first message = %+v, want the empty room with join URL %s", first, opened.JoinURL)
	}
	rooms := "/api/rooms/" + opened.Code
	asVoter := map[string]string{browserIDHeader: testBrowserID}
	changes := []struct {
		name, method, path, body string
		headers                  map[string]string
		shows                    func(roomResponse, bool) bool
	}{
		{"a new question", http.MethodPost, rooms + "/questions", questionBody("Is this live?"), nil,
			func(r roomResponse, _ bool) bool { return len(r.Questions) == 1 }},
		{"a vote", http.MethodPut, rooms + "/questions/1/vote", "", asVoter,
			func(r roomResponse, isVoter bool) bool {
				return r.Questions[0].Votes == 1 && r.Questions[0].Voted == isVoter
			}},
		{"a vote taken back", http.MethodDelete, rooms + "/questions/1/vote", "", asVoter,
			func(r roomResponse, _ bool) bool { return r.Questions[0].Votes == 0 && !r.Questions[0].Voted }},
		{"closing", http.MethodPut, rooms + "/closed", "", map[string]string{"Authorization": "Bearer " + opened.PresenterKey},
			func(r roomResponse, _ bool) bool { return r.Closed }},
	}
	for _, change := range changes {
		sentAt := time.Now()
		call(t, server, change.method, change.path, change.body, change.headers)

		forVoter, forOther := nextRoom(t, voter), nextRoom(t, other)

		if took := time.Since(sentAt); took > time.Second {
			t.Errorf("%s took %s to arrive", change.name, took)
		}
		if !change.shows(forVoter, true) || !change.shows(forOther, false) {
			t.Errorf("%s: voter got %+v, other got %+v", change.name, forVoter, forOther)
		}
	}
}

func TestWatchRoom_RepeatedActionsAndOtherRooms_SendNothing(t *testing.T) {
	server := liveServer(t)
	watched, elsewhere := openLiveRoom(t, server), openLiveRoom(t, server)
	call(t, server, http.MethodPost, "/api/rooms/"+watched.Code+"/questions", questionBody("Why Go?"), nil)
	conn := watchAs(t, server, watched.Code, testBrowserID)
	nextRoom(t, conn)

	call(t, server, http.MethodPost, "/api/rooms/"+elsewhere.Code+"/questions", questionBody("Only there?"), nil)
	call(t, server, http.MethodDelete, "/api/rooms/"+watched.Code+"/questions/1/vote", "", map[string]string{browserIDHeader: testBrowserID})

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if _, content, err := conn.Read(ctx); err == nil {
		t.Errorf("got a message without a change: %s", content)
	}
}

func TestWatchRoom_UnacceptableClientData_ClosesWithPolicyViolation(t *testing.T) {
	server := liveServer(t)
	opened := openLiveRoom(t, server)
	valid := `{"browserId":"` + testBrowserID + `"}`
	tests := []struct {
		name     string
		kind     websocket.MessageType
		messages []string
	}{
		{"WHEN the first message is not JSON THEN it is closed", websocket.MessageText, []string{"hello"}},
		{"WHEN the id is malformed THEN it is closed", websocket.MessageText, []string{`{"browserId":"short"}`}},
		{"WHEN there is another field THEN it is closed", websocket.MessageText, []string{`{"browserId":"` + testBrowserID + `","name":"Ana"}`}},
		{"WHEN the field is written differently THEN it is closed", websocket.MessageText, []string{`{"BrowserId":"` + testBrowserID + `"}`}},
		{"WHEN the first message is binary THEN it is closed", websocket.MessageBinary, []string{valid}},
		{"WHEN the client sends more THEN it is closed", websocket.MessageText, []string{valid, valid}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			conn := dialRoom(t, server, opened.Code)
			for _, message := range tc.messages {
				if err := conn.Write(testContext(t), tc.kind, []byte(message)); err != nil {
					t.Fatal(err)
				}
			}
			ctx := testContext(t)
			var err error
			for err == nil {
				_, _, err = conn.Read(ctx)
			}
			if got := websocket.CloseStatus(err); got != websocket.StatusPolicyViolation {
				t.Errorf("close status = %v (%v), want 1008", got, err)
			}
		})
	}
}

func TestWatchRoom_RefusedUpgrades(t *testing.T) {
	server := liveServer(t)
	opened := openLiveRoom(t, server)
	tests := []struct {
		name, code, origin string
		status             int
	}{
		{"WHEN no room has the code THEN it answers 404", "NOROOM", "", http.StatusNotFound},
		{"WHEN another site's page connects THEN it is forbidden", opened.Code, "https://elsewhere.example", http.StatusForbidden},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			options := &websocket.DialOptions{HTTPHeader: http.Header{}}
			if tc.origin != "" {
				options.HTTPHeader.Set("Origin", tc.origin)
			}
			// Not through the contract check: it lists no 403 for this operation.
			target := server
			if tc.origin != "" {
				target = httptest.NewServer(newServer())
				t.Cleanup(target.Close)
				tc.code = openLiveRoom(t, target).Code
			}

			conn, response, err := websocket.Dial(testContext(t), target.URL+"/api/rooms/"+tc.code+"/updates", options)

			if err == nil {
				_ = conn.CloseNow()
				t.Fatal("the upgrade was accepted")
			}
			if response == nil || response.StatusCode != tc.status {
				t.Errorf("response = %v, want %d", response, tc.status)
			}
		})
	}
}

func TestRoomStore_Watchers_NeverBlockChangesAndCanLeave(t *testing.T) {
	store := newRoomStore()
	opened := store.open()
	stalled, leaveStalled, _ := store.watch(opened.code)
	leaving, leave, _ := store.watch(opened.code)
	leave()

	var posting sync.WaitGroup
	for range 50 {
		posting.Go(func() { _, _ = store.addQuestion(opened.code, "Busy?") })
		posting.Go(func() {
			_, unsubscribe, _ := store.watch(opened.code)
			unsubscribe()
		})
	}
	posting.Wait()
	leaveStalled()

	if len(stalled) != 1 || len(leaving) != 0 {
		t.Errorf("signals: stalled %d, left %d, want 1 and 0", len(stalled), len(leaving))
	}
	if left := len(store.rooms[opened.code].watchers); left != 0 {
		t.Errorf("%d watchers remain", left)
	}
}
