package main

import (
	"errors"
	"sync"
	"testing"
)

func roomWithPeople(t *testing.T, store *roomStore, people int) (code, hostToken string) {
	t.Helper()
	code, hostToken = store.create()
	for joined := 1; joined < people; joined++ {
		if _, err := store.join(code); err != nil {
			t.Fatalf("join number %d: %v", joined, err)
		}
	}
	return code, hostToken
}

func TestRoomStore_JoinNearCapacity(t *testing.T) {
	tests := []struct {
		name       string
		people     int
		wantErr    error
		wantPeople int
	}{
		{"WHEN the room holds 66 people THEN the join gets a token AND the room counts 67 people", 66, nil, 67},
		{"WHEN the room holds 67 people THEN the join is refused as full AND the room still counts 67 people", 67, errRoomFull, 67},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := newTestRoomStore()
			code, hostToken := roomWithPeople(t, store, tc.people)

			token, err := store.join(code)

			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if err == nil && !participantTokenShape.MatchString(token) {
				t.Errorf("token %q: want a 32-digit hex token", token)
			}
			if snapshot, _ := store.room(code, hostToken); snapshot.participants != tc.wantPeople {
				t.Errorf("participants = %d, want %d", snapshot.participants, tc.wantPeople)
			}
		})
	}
}

func TestRoomStore_ConcurrentJoins_RoomStopsAt67People(t *testing.T) {
	const joiners = 100
	store := newTestRoomStore()
	code, hostToken := store.create()
	start := make(chan struct{})
	errs := make([]error, joiners)
	var wg sync.WaitGroup
	for i := range joiners {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, errs[i] = store.join(code)
		}()
	}

	close(start)
	wg.Wait()

	joined, refused := 0, 0
	for _, err := range errs {
		switch {
		case err == nil:
			joined++
		case errors.Is(err, errRoomFull):
			refused++
		default:
			t.Errorf("unexpected join error: %v", err)
		}
	}
	if joined != maxPeopleInRoom-1 || refused != joiners-joined {
		t.Errorf("joined = %d, refused = %d, want %d and %d", joined, refused, maxPeopleInRoom-1, joiners-maxPeopleInRoom+1)
	}
	if snapshot, err := store.room(code, hostToken); err != nil || snapshot.participants != maxPeopleInRoom {
		t.Errorf("room = %+v, %v, want %d participants", snapshot, err, maxPeopleInRoom)
	}
}
