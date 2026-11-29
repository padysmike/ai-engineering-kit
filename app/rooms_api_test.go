package main

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testBrowserID = "0f8b6c1e-52a4-4d0a-9c53-7d1f2b9a6e41"

func requestOpenRoom(t *testing.T, server http.Handler) openedRoomResponse {
	t.Helper()
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/rooms", nil))
	if rec.Code != http.StatusCreated {
		t.Fatalf("opening a room: status = %d", rec.Code)
	}
	var opened openedRoomResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &opened); err != nil {
		t.Fatalf("opening a room: %v", err)
	}
	return opened
}

func requestRoom(server http.Handler, code, browserID string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/api/rooms/"+code, nil)
	if browserID != "" {
		request.Header.Set(browserIDHeader, browserID)
	}
	rec := httptest.NewRecorder()
	server.ServeHTTP(rec, request)
	return rec
}

func TestOpenRoom_NewRoom_AnswersCodeKeyAndJoinURL(t *testing.T) {
	server := contractCheckedServer(t)

	opened := requestOpenRoom(t, server)

	if want := "http://example.com/#/rooms/" + opened.Code; opened.JoinURL != want {
		t.Errorf("joinUrl = %q, want %q", opened.JoinURL, want)
	}
	if strings.Contains(opened.JoinURL, opened.PresenterKey) {
		t.Error("joinUrl holds the presenter key")
	}
}

func TestGetRoom_CodeInEitherCase_AnswersTheEmptyRoom(t *testing.T) {
	tests := []struct {
		name  string
		typed func(string) string
	}{
		{"WHEN the code is typed as answered THEN the room is returned", func(code string) string { return code }},
		{"WHEN the code is typed in lowercase THEN the room is returned with its upper case code", strings.ToLower},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := contractCheckedServer(t)
			opened := requestOpenRoom(t, server)

			rec := requestRoom(server, tc.typed(opened.Code), testBrowserID)

			want := `{"code":"` + opened.Code + `","joinUrl":"` + opened.JoinURL + `","closed":false,"questions":[]}`
			if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
				t.Errorf("got %d %s, want 200 %s", rec.Code, rec.Body, want)
			}
		})
	}
}

func TestGetRoom_Refusals(t *testing.T) {
	tests := []struct {
		name, code, browserID, message string
		status                         int
	}{
		{"WHEN no room has the code THEN it is not found", "NOROOM", testBrowserID, roomNotFoundMessage, http.StatusNotFound},
		{"WHEN the text is not shaped like a code THEN it is not found", "abc", testBrowserID, roomNotFoundMessage, http.StatusNotFound},
		{"WHEN the browser id is missing THEN the request is invalid", "NOROOM", "", invalidRequestMessage, http.StatusBadRequest},
		{"WHEN the browser id is too short THEN the request is invalid", "NOROOM", "abc", invalidRequestMessage, http.StatusBadRequest},
		{"WHEN the browser id has other characters THEN the request is invalid", "NOROOM", "0f8b6c1e_52a4_4d0a", invalidRequestMessage, http.StatusBadRequest},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// A bad browser id breaks the contract on purpose, so these
			// requests skip the contract check; the next test covers 404.
			rec := requestRoom(newServer(), tc.code, tc.browserID)

			want := `{"message":"` + tc.message + `"}`
			if rec.Code != tc.status || strings.TrimSpace(rec.Body.String()) != want {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tc.status, want)
			}
		})
	}
}

func TestGetRoom_UnknownCode_RefusalFollowsTheContract(t *testing.T) {
	server := contractCheckedServer(t)

	rec := requestRoom(server, "NOROOM", testBrowserID)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d", rec.Code)
	}
}

func TestGetRoom_RoomOfAnotherServerInstance_IsNotFound(t *testing.T) {
	opened := requestOpenRoom(t, contractCheckedServer(t))
	restarted := contractCheckedServer(t)

	rec := requestRoom(restarted, opened.Code, testBrowserID)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want 404", rec.Code)
	}
}

func TestOpenRoom_JoinURLBase(t *testing.T) {
	tests := []struct {
		name, publicURL, wantBase string
		overTLS                   bool
	}{
		{"WHEN no public URL is set THEN the host of the request is used", "", "http://qa.test:8080", false},
		{"WHEN no public URL is set AND the request uses TLS THEN the scheme is https", "", "https://qa.test:8080", true},
		{"WHEN a public URL is set THEN it replaces the scheme and host", "https://qa.example.com", "https://qa.example.com", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := newServerWithPublicURL(tc.publicURL)
			request := httptest.NewRequest(http.MethodPost, "/api/rooms", nil)
			request.Host = "qa.test:8080"
			if tc.overTLS {
				request.TLS = &tls.ConnectionState{}
			}
			rec := httptest.NewRecorder()

			server.ServeHTTP(rec, request)

			if want := `"joinUrl":"` + tc.wantBase + `/#/rooms/`; !strings.Contains(rec.Body.String(), want) {
				t.Errorf("body %s lacks %s", rec.Body, want)
			}
		})
	}
}
