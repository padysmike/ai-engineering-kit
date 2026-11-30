package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
)

const headerReadTimeout = 10 * time.Second

func main() {
	srv, err := configuredServer(os.Getenv)
	if err != nil {
		log.Fatalf("not starting: %v", err)
	}
	log.Printf("listening on %s", srv.Addr)
	log.Fatal(srv.ListenAndServe())
}

func configuredServer(getenv func(string) string) (*http.Server, error) {
	publicURL, err := parsePublicURL(getenv(publicURLEnv))
	if err != nil {
		return nil, err
	}
	addr := getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	rooms := newRoomStore()
	server := &http.Server{Addr: addr, Handler: newServerFor(rooms, publicURL), ReadHeaderTimeout: headerReadTimeout}
	cleanup, stopCleanup := context.WithCancel(context.Background())
	server.RegisterOnShutdown(stopCleanup)
	go rooms.removeExpiredEvery(cleanup, cleanupInterval)
	return server, nil
}
