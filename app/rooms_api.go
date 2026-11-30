package main

import (
	"encoding/json"
	"log"
	"net/http"
	"regexp"
)

const (
	browserIDHeader       = "X-Browser-Id"
	invalidRequestMessage = "The request is not valid"
	roomNotFoundMessage   = "This room does not exist"
)

var browserIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{16,64}$`)

type roomAPI struct {
	rooms     *roomStore
	publicURL string
}

type openedRoomResponse struct {
	Code         string `json:"code"`
	PresenterKey string `json:"presenterKey"`
	JoinURL      string `json:"joinUrl"`
}

type roomResponse struct {
	Code      string             `json:"code"`
	JoinURL   string             `json:"joinUrl"`
	Closed    bool               `json:"closed"`
	Questions []questionResponse `json:"questions"`
}

type errorResponse struct {
	Message string `json:"message"`
}

func (a roomAPI) register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rooms", a.openRoom)
	mux.HandleFunc("GET /api/rooms/{code}", a.getRoom)
	mux.HandleFunc("GET /api/rooms/{code}/qr", a.getRoomQrCode)
	mux.HandleFunc("POST /api/rooms/{code}/questions", a.postQuestion)
	mux.HandleFunc("PUT /api/rooms/{code}/closed", a.closeRoom)
	mux.HandleFunc("PUT /api/rooms/{code}/questions/{questionId}/answered", a.markQuestionAnswered)
	mux.HandleFunc("PUT /api/rooms/{code}/questions/{questionId}/vote", a.upvoteQuestion)
	mux.HandleFunc("DELETE /api/rooms/{code}/questions/{questionId}/vote", a.takeBackVote)
	mux.HandleFunc("PUT /api/rooms/{code}/questions/{questionId}/reactions/{emoji}", a.reactToQuestion)
	mux.HandleFunc("DELETE /api/rooms/{code}/questions/{questionId}/reactions/{emoji}", a.removeReaction)
	mux.HandleFunc("GET /api/rooms/{code}/updates", a.watchRoom)
}

func (a roomAPI) openRoom(w http.ResponseWriter, r *http.Request) {
	opened, err := a.rooms.openWithinCap()
	if err != nil {
		refuseRoomError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, openedRoomResponse{
		Code:         opened.code,
		PresenterKey: opened.presenterKey,
		JoinURL:      joinURL(a.publicURL, r, opened.code),
	})
}

func (a roomAPI) getRoom(w http.ResponseWriter, r *http.Request) {
	browserID, ok := readBrowserID(w, r)
	if !ok {
		return
	}
	found, ok := a.rooms.snapshotFor(r.PathValue("code"), browserID)
	if !ok {
		refuse(w, http.StatusNotFound, roomNotFoundMessage)
		return
	}
	writeJSON(w, http.StatusOK, a.roomResponseFor(r, found))
}

// roomResponseFor is a room as the answer to r shows it. For a WebSocket, r is
// the upgrade request, so joinUrl starts with http or https there too.
func (a roomAPI) roomResponseFor(r *http.Request, found roomView) roomResponse {
	return roomResponse{
		Code:      found.code,
		JoinURL:   joinURL(a.publicURL, r, found.code),
		Closed:    found.closed,
		Questions: questionResponses(found.questions),
	}
}

// readBrowserID returns the browser id of the request. It answers the refusal
// itself and returns false when there is none or it is malformed.
func readBrowserID(w http.ResponseWriter, r *http.Request) (string, bool) {
	browserID := r.Header.Get(browserIDHeader)
	if !browserIDPattern.MatchString(browserID) {
		refuse(w, http.StatusBadRequest, invalidRequestMessage)
		return "", false
	}
	return browserID, true
}

func refuse(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Message: message})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("writing the response: %v", err)
	}
}
