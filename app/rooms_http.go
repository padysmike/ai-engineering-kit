package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strings"
)

const (
	messageRoomNotFound = "Room not found"
	messageJoinFirst    = "Join the room first"
)

type membershipResponse struct {
	RoomCode         string `json:"roomCode"`
	ParticipantToken string `json:"participantToken"`
}

type roomResponse struct {
	RoomCode     string     `json:"roomCode"`
	Participants int        `json:"participants"`
	Tilting      bool       `json:"tilting"`
	Questions    []struct{} `json:"questions"`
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
		snapshot, err := store.room(r.PathValue("roomCode"), bearerToken(r))
		if err != nil {
			writeFailure(w, err)
			return
		}
		writeJSON(w, http.StatusOK, roomResponse{
			RoomCode:     snapshot.code,
			Participants: snapshot.participants,
			Questions:    []struct{}{},
		})
	})
}

func bearerToken(r *http.Request) string {
	token, _ := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	return token
}

func writeFailure(w http.ResponseWriter, err error) {
	if errors.Is(err, errNotAParticipant) {
		writeJSON(w, http.StatusUnauthorized, errorResponse{Message: messageJoinFirst})
		return
	}
	writeJSON(w, http.StatusNotFound, errorResponse{Message: messageRoomNotFound})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("writing a response: %v", err)
	}
}
