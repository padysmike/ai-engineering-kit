package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func environment(values map[string]string) func(string) string {
	return func(name string) string { return values[name] }
}

func TestConfiguredServer_InvalidPublicURL_RefusesToStart(t *testing.T) {
	values := []string{
		"qa.example.com", "ftp://qa.example.com", "HTTPS://qa.example.com", "https://",
		"https://qa.example.com/app", "https://qa.example.com//", "https://qa.example.com?a=1",
		"https://qa.example.com?", "https://qa.example.com#top", "https://qa.example.com#",
		"https://user@qa.example.com", "https://qa.example.com:", "https://qa.example.com:0",
		"https://qa.example.com:70000", "https://qa.example.com:port", "https://:8080",
		"https://qa example.com", " https://qa.example.com",
	}
	for _, value := range values {
		t.Run("WHEN PUBLIC_URL is "+value+" THEN the server does not start", func(t *testing.T) {
			server, err := configuredServer(environment(map[string]string{publicURLEnv: value}))

			if server != nil || err == nil || !strings.Contains(err.Error(), publicURLEnv) {
				t.Errorf("server = %v, err = %v, want only an error naming %s", server, err, publicURLEnv)
			}
		})
	}
}

func TestConfiguredServer_ValidSettings(t *testing.T) {
	tests := []struct {
		name, publicURL, addr, wantAddr, wantJoinBase string
	}{
		{"WHEN nothing is set THEN it listens on port 8080 AND links use the request host", "", "", ":8080", "http://example.com"},
		{"WHEN an address is set THEN it listens there", "", "127.0.0.1:9000", "127.0.0.1:9000", "http://example.com"},
		{"WHEN PUBLIC_URL ends in a slash THEN the slash is ignored", "https://qa.example.com/", "", ":8080", "https://qa.example.com"},
		{"WHEN PUBLIC_URL has a port THEN links keep it", "http://192.168.1.20:8080", "", ":8080", "http://192.168.1.20:8080"},
		{"WHEN PUBLIC_URL is an IPv6 address THEN links keep it", "http://[fd00::1]:8080", "", ":8080", "http://[fd00::1]:8080"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server, err := configuredServer(environment(map[string]string{publicURLEnv: tc.publicURL, "ADDR": tc.addr}))
			if err != nil {
				t.Fatal(err)
			}
			rec := httptest.NewRecorder()

			server.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/rooms", nil))

			want := `"joinUrl":"` + tc.wantJoinBase + `/#/rooms/`
			if server.Addr != tc.wantAddr || !strings.Contains(rec.Body.String(), want) {
				t.Errorf("addr = %q, body = %s", server.Addr, rec.Body)
			}
		})
	}
}
