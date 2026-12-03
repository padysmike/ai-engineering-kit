package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
)

const (
	messageRoomNotFound     = "Room not found"
	messageJoinFirst        = "Join the room first"
	messageQuestionEmpty    = "Write a question first"
	messageQuestionTooLong  = "A question can have at most 280 characters"
	messageQuestionUnread   = "The question could not be read"
	messageQuestionMissing  = "Question not found"
	messageAlreadyUpvoted   = "You have already upvoted this question"
	messageRoomFull         = "This room is full: 67 people are already in it"
	maxQuestionRequestBytes = 64 << 10
)

type membershipResponse struct {
	RoomCode         string `json:"roomCode"`
	ParticipantToken string `json:"participantToken"`
}

type roomResponse struct {
	RoomCode     string             `json:"roomCode"`
	Participants int                `json:"participants"`
	Tilting      bool               `json:"tilting"`
	Questions    []questionResponse `json:"questions"`
}

type newQuestionRequest struct {
	Text string `json:"text"`
}

type questionResponse struct {
	ID      string `json:"id"`
	Text    string `json:"text"`
	Upvotes int    `json:"upvotes"`
}

func questionResponseOf(q questionSnapshot) questionResponse {
	return questionResponse{ID: q.id, Text: q.text, Upvotes: q.upvotes}
}

type errorResponse struct {
	Message string `json:"message"`
}

func handleRooms(mux *http.ServeMux, store *roomStore) {
	mux.HandleFunc("POST /api/rooms", func(w http.ResponseWriter, _ *http.Request) {
		code, token := store.create()
		writeJSON(w, http.StatusCreated, membershipResponse{RoomCode: code, ParticipantToken: token})
	})
	mux.HandleFunc("POST /api/rooms/{roomCode}/participants", func(w http.ResponseWriter, r *http.Request) {
		code := r.PathValue("roomCode")
		token, err := store.join(code)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, membershipResponse{RoomCode: code, ParticipantToken: token})
	})
	mux.HandleFunc("GET /api/rooms/{roomCode}", func(w http.ResponseWriter, r *http.Request) {
		room, err := readRoom(store, r.PathValue("roomCode"), bearerToken(r))
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
	handleQuestions(mux, store)
}

func handleQuestions(mux *http.ServeMux, store *roomStore) {
	mux.HandleFunc("POST /api/rooms/{roomCode}/questions", func(w http.ResponseWriter, r *http.Request) {
		var asked newQuestionRequest
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxQuestionRequestBytes)).Decode(&asked); err != nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Message: messageQuestionUnread})
			return
		}
		q, err := store.ask(r.PathValue("roomCode"), bearerToken(r), asked.Text)
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, questionResponseOf(q))
	})
	mux.HandleFunc("POST /api/rooms/{roomCode}/questions/{questionId}/upvotes", func(w http.ResponseWriter, r *http.Request) {
		q, err := store.upvote(r.PathValue("roomCode"), bearerToken(r), r.PathValue("questionId"))
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, questionResponseOf(q))
	})
}

func readRoom(store *roomStore, code, token string) (roomResponse, error) {
	snapshot, err := store.room(code, token)
	if err != nil {
		return roomResponse{}, err
	}
	questions, err := store.questions(code, token)
	if err != nil {
		return roomResponse{}, err
	}
	room := roomResponse{RoomCode: snapshot.code, Participants: snapshot.participants, Tilting: snapshot.tilting, Questions: make([]questionResponse, len(questions))}
	for i, q := range questions {
		room.Questions[i] = questionResponseOf(q)
	}
	return room, nil
}

func bearerToken(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token
}

func writeFailure(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNotAParticipant):
		writeJSON(w, http.StatusUnauthorized, errorResponse{Message: messageJoinFirst})
	case errors.Is(err, errQuestionEmpty):
		writeJSON(w, http.StatusBadRequest, errorResponse{Message: messageQuestionEmpty})
	case errors.Is(err, errQuestionTooLong):
		writeJSON(w, http.StatusBadRequest, errorResponse{Message: messageQuestionTooLong})
	case errors.Is(err, errQuestionMissing):
		writeJSON(w, http.StatusNotFound, errorResponse{Message: messageQuestionMissing})
	case errors.Is(err, errAlreadyUpvoted):
		writeJSON(w, http.StatusConflict, errorResponse{Message: messageAlreadyUpvoted})
	case errors.Is(err, errRoomFull):
		writeJSON(w, http.StatusConflict, errorResponse{Message: messageRoomFull})
	default:
		writeJSON(w, http.StatusNotFound, errorResponse{Message: messageRoomNotFound})
	}
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("writing a response: %v", err)
	}
}
