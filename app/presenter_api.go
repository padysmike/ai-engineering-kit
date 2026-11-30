package main

import (
	"net/http"
	"strings"
)

const onlyPresenterMessage = "Only the presenter can do this"

func (a roomAPI) closeRoom(w http.ResponseWriter, r *http.Request) {
	if err := a.rooms.closeRoom(r.PathValue("code"), bearerToken(r)); err != nil {
		refuseRoomError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a roomAPI) markQuestionAnswered(w http.ResponseWriter, r *http.Request) {
	err := a.rooms.markAnswered(r.PathValue("code"), r.PathValue("questionId"), bearerToken(r))
	if err != nil {
		refuseRoomError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// bearerToken is the token of the Authorization header, or "" without one.
func bearerToken(r *http.Request) string {
	scheme, token, _ := strings.Cut(r.Header.Get("Authorization"), " ")
	if !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}
