package main

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed web
var webFS embed.FS

func newServer() http.Handler {
	return newServerWithPublicURL("")
}

func newServerWithPublicURL(publicURL string) http.Handler {
	return newServerFor(newRoomStore(), publicURL)
}

func newServerFor(rooms *roomStore, publicURL string) http.Handler {
	mux := http.NewServeMux()
	roomAPI{rooms: rooms, publicURL: publicURL}.register(mux)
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
