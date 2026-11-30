package main

import (
	"net/http"
	"testing"
	"time"
)

func TestWatchRoom_AnsweredMark_ArrivesWithinASecondForEveryViewer(t *testing.T) {
	tests := []struct {
		name   string
		closed bool
	}{
		{"WHEN the room is open THEN every viewer sees the mark in time", false},
		{"WHEN the room is closed THEN every viewer sees the mark in time", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			server := liveServer(t)
			opened := openLiveRoom(t, server)
			rooms := "/api/rooms/" + opened.Code
			asPresenter := map[string]string{"Authorization": "Bearer " + opened.PresenterKey}
			call(t, server, http.MethodPost, rooms+"/questions", questionBody("Why Go?"), nil)
			if tc.closed {
				call(t, server, http.MethodPut, rooms+"/closed", "", asPresenter)
			}
			viewers := []string{testBrowserID, secondViewerID}
			first, second := watchAs(t, server, opened.Code, viewers[0]), watchAs(t, server, opened.Code, viewers[1])
			nextRoom(t, first)
			nextRoom(t, second)
			sentAt := time.Now()

			status := call(t, server, http.MethodPut, rooms+"/questions/1/answered", "", asPresenter)
			seen := []roomResponse{nextRoom(t, first), nextRoom(t, second)}

			if took := time.Since(sentAt); status != http.StatusNoContent || took > liveDeadline {
				t.Errorf("status = %d, the mark took %s to arrive", status, took)
			}
			for i, room := range seen {
				if len(room.Questions) != 1 || !room.Questions[0].Answered || room.Closed != tc.closed {
					t.Errorf("viewer %d got %+v", i+1, room)
				}
			}
		})
	}
}
