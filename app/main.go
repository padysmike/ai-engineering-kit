package main

import (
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
	return &http.Server{Addr: addr, Handler: newServerWithPublicURL(publicURL), ReadHeaderTimeout: headerReadTimeout}, nil
}
