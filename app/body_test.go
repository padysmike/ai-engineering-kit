package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func jsonBodyOfSize(size int) string {
	const frame = `{"text":""}`
	return `{"text":"` + strings.Repeat("a", size-len(frame)) + `"}`
}

func TestDecodeBody(t *testing.T) {
	tests := []struct {
		name, body string
		accepted   bool
	}{
		{"WHEN the body is exactly 16 KiB THEN it is decoded", jsonBodyOfSize(16384), true},
		{"WHEN the body is one byte over 16 KiB THEN it is refused", jsonBodyOfSize(16385), false},
		{"WHEN only trailing space goes over 16 KiB THEN it is refused", `{"text":"a"}` + strings.Repeat(" ", 16384), false},
		{"WHEN the body is not JSON THEN it is refused", "text", false},
		{"WHEN the body is empty THEN it is refused", "", false},
		{"WHEN more follows the JSON value THEN it is refused", `{"text":"a"} extra`, false},
		{"WHEN a field has the wrong type THEN it is refused", `{"text":1}`, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			var target struct{ Text string }

			accepted := decodeBody(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(tc.body)), &target)

			refused := rec.Code == http.StatusBadRequest && strings.Contains(rec.Body.String(), `"message":"The request is not valid"`)
			if accepted != tc.accepted || refused == tc.accepted {
				t.Errorf("accepted = %t, answer = %d %s", accepted, rec.Code, rec.Body)
			}
		})
	}
}
