package main

import (
	"crypto/rand"
	"embed"
	"io/fs"
	"net/http"
	"time"
)

//go:embed web
var webFS embed.FS

func newServer() http.Handler {
	mux := http.NewServeMux()
	handleRooms(mux, newRoomStore(rand.Reader, time.Now))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		panic(err)
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	return mux
}
