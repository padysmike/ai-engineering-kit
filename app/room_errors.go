package main

import (
	"errors"
	"log"
	"net/http"
)

const (
	roomClosedMessage       = "The room is closed"
	questionAnsweredMessage = "The question is answered"
	serverFullMessage       = "No more rooms can be opened right now. Try again later."
	roomFullMessage         = "This room is full and cannot take more questions"
)

var roomRefusals = []struct {
	err     error
	status  int
	message string
}{
	{errRoomNotFound, http.StatusNotFound, roomNotFoundMessage},
	{errQuestionNotFound, http.StatusNotFound, questionNotFoundMessage},
	{errPresenterKeyUnset, http.StatusUnauthorized, onlyPresenterMessage},
	{errPresenterKeyWrong, http.StatusForbidden, onlyPresenterMessage},
	{errRoomClosed, http.StatusConflict, roomClosedMessage},
	{errQuestionAnswered, http.StatusConflict, questionAnsweredMessage},
	{errServerFull, http.StatusConflict, serverFullMessage},
	{errRoomFull, http.StatusConflict, roomFullMessage},
}

// refuseRoomError answers the refusal that belongs to an error of the room store.
func refuseRoomError(w http.ResponseWriter, err error) {
	for _, refusal := range roomRefusals {
		if errors.Is(err, refusal.err) {
			refuse(w, refusal.status, refusal.message)
			return
		}
	}
	log.Printf("unexpected room error: %v", err)
	w.WriteHeader(http.StatusInternalServerError)
}
