package main

import (
	"testing"
)

func TestRoomTilting(t *testing.T) {
	tests := []struct {
		name      string
		questions int
		want      bool
	}{
		{"WHEN the room has no questions THEN it does not tilt", 0, false},
		{"WHEN the room has one question fewer than the threshold THEN it does not tilt", tiltAtQuestions - 1, false},
		{"WHEN the room reaches the threshold THEN it tilts", tiltAtQuestions, true},
		{"WHEN the room has more questions than the threshold THEN it still tilts", tiltAtQuestions + 1, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestRoomStore()
			code, token := store.create()
			for range tc.questions {
				if _, err := store.ask(code, token, "Hello?"); err != nil {
					t.Fatal(err)
				}
			}

			snapshot, err := store.room(code, token)

			if err != nil || snapshot.tilting != tc.want {
				t.Errorf("room = %+v, %v; want tilting %t", snapshot, err, tc.want)
			}
		})
	}
}
