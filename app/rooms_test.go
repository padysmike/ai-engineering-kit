package main

import (
	"regexp"
	"slices"
	"sync"
	"testing"
)

func TestRoomStore_Open_CodeHasSixUpperCaseLettersOrDigits(t *testing.T) {
	rooms := newRoomStore()

	opened := rooms.open()

	if !regexp.MustCompile(`^[A-Z0-9]{6}$`).MatchString(opened.code) {
		t.Errorf("code = %q", opened.code)
	}
	if len(opened.presenterKey) < 20 {
		t.Errorf("presenter key %q is too short to be unguessable", opened.presenterKey)
	}
}

func TestRoomStore_Open_CodeIsTaken_AnotherCodeIsUsed(t *testing.T) {
	codes := []string{"AAAAAA", "AAAAAA", "BBBBBB"}
	rooms := newRoomStore()
	rooms.newCode = func() string {
		next := codes[0]
		codes = codes[1:]
		return next
	}
	first := rooms.open()

	second := rooms.open()

	kept, _ := rooms.find("AAAAAA")
	if second.code != "BBBBBB" || kept != first {
		t.Errorf("second code = %q, first room kept = %t", second.code, kept == first)
	}
}

func TestRoomStore_OpenConcurrently_EveryRoomIsKeptWithItsOwnKey(t *testing.T) {
	const roomCount = 50
	rooms := newRoomStore()
	opened := make([]room, roomCount)
	var group sync.WaitGroup

	for i := range roomCount {
		group.Go(func() {
			opened[i] = rooms.open()
			rooms.find(opened[i].code)
		})
	}
	group.Wait()

	keys := make([]string, 0, roomCount)
	for _, each := range opened {
		if found, ok := rooms.find(each.code); !ok || found != each {
			t.Errorf("room %q was not kept", each.code)
		}
		keys = append(keys, each.presenterKey)
	}
	slices.Sort(keys)
	if len(slices.Compact(keys)) != roomCount {
		t.Error("two rooms share a presenter key")
	}
}
